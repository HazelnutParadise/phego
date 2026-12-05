package runtime

import (
	"math"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// Calls of leaf functions in the fast chain (W-17 stage 9B, batch four;
// REQ-001, REQ-025, REQ-026).
//
// A call of a user function costs the call workload about 21 dispatches of
// the instruction loop for `$s = add($s, $i)`: the Loads, Pushes and Call,
// the callee's prologue, its body and Return, and the Store. The loop round
// leaves the chain at every Call, so none of the loop runs there.
//
// A leaf is a function whose quickened code is only its prologue (Locals
// and the parameter Stores), quickened arithmetic and comparisons into
// registers, and a Return of a register, optionally through a Load of a
// variable. Run on scalars, such a body can do nothing PHP code observes
// except produce its result: it raises no warning (every operation takes
// its plain numeric path or the call is not made here), throws nothing,
// runs no destructor, writes no variable of the caller and polls nothing.
// The chain then makes the call without a frame (fCall): the arguments,
// the callee's registers and variables live in a scratch window past the
// top of the value stack, and the result goes to the Call's destination.
//
// What a frame and the instruction loop would have done that stays
// visible, and how fCall keeps it:
//   - steps: every instruction of the caller's [Load]... [Push]... Call and
//     of the callee is charged, op.n in all; the step check that ends a
//     run on its limit or polls never falls inside (runFast's rule).
//   - the frames and calls limits: push fails a call when the depth or the
//     number of calls would pass them. fCall takes the plain path instead,
//     which fails the same way, and counts the call in x.calls as push
//     does.
//   - cancellation: Call polls after entering the frame and Return after
//     leaving it. fCall looks at the context before it changes anything
//     and takes the plain path when it is cancelled, so a cancellation
//     that arrives before the call is seen at the Call's poll as before. A
//     cancellation that arrives while the few nanoseconds of the call run
//     is seen at the next poll, as if it had arrived just after the
//     Return's poll. Nothing the call runs can cancel the context: it
//     writes no output and calls no host code.
//   - the called scope (static::): push sets it for the callee and the
//     return restores the caller's; fCall leaves the caller's.
//   - anything else: an argument that is undefined, a reference, an array
//     or object, an operation whose operands are not both numbers, an
//     overflow, a division by zero, a stop, a pending call or call
//     information, or a full value stack chunk takes the plain path at the
//     first Load, having changed nothing.
type vmLeaf struct {
	// stores are the prologue's parameter Stores: the register they read
	// and the window slot of the variable they write.
	stores [][2]int32
	// body is the callee's arithmetic as fastOps over the leaf's window
	// (registers, then variables); only code, gen, bop, xc, yc, x, y and
	// dst are used.
	body []fastOp
	// load is the slot of the variable a final Load reads, or -1; ret the
	// register the Return returns.
	load, ret int32
	nwin      int     // registers and variables
	steps     int     // the callee's instructions the call runs
	written   []int32 // the slots fCall writes, cleared again after the call
}

// fastCall is the operand of an fCall: the leaf it calls and the window
// slots of the variables its Loads send as the arguments.
type fastCall struct {
	leaf *vmLeaf
	args []int32
}

// leafOf decides whether f is a leaf and describes it. It reads f.quick, so
// it runs after quicken.
func leafOf(f *vmFunction) *vmLeaf {
	if f.unsupported != "" || f.closure || len(f.captures) > 0 || f.generator || f.byRef ||
		f.handlers != nil || f.variadic || f.anyByRef || f.typed || f.returnType != "" || !f.noThis ||
		f.params == 0 || f.required > f.params || len(f.quick) == 0 || &f.quick[0] == &f.code[0] ||
		f.nvals+f.locals > math.MaxInt32/2 {
		return nil
	}
	pro := &f.quick[0]
	if pro.op != opQuickPrologue {
		return nil
	}
	k, m := int(pro.a), int(pro.b)
	lf := &vmLeaf{nwin: f.nvals + f.locals, steps: k + m, load: -1}
	// The variable each location register names: only the prologue's
	// Locals set them, so later instructions see these.
	loc := make(map[uint32]int32, k)
	for i := 0; i < k; i++ {
		in := &f.code[i]
		if int(in.b) >= f.locals || int(in.a) >= f.nlocs {
			return nil
		}
		loc[in.a] = int32(f.nvals) + int32(in.b)
	}
	// set records the slots that hold a value at each point, so that no
	// operand reads a slot that would be undefined in the plain run (which
	// warns) or that fCall did not write.
	set := make(map[int32]bool)
	for i := 0; i < f.params; i++ {
		set[int32(i)] = true
		lf.written = append(lf.written, int32(i))
	}
	for i := k; i < k+m; i++ {
		in := &f.code[i]
		slot, ok := loc[in.a]
		if !ok || int(in.b) >= f.params {
			return nil
		}
		lf.stores = append(lf.stores, [2]int32{int32(in.b), slot})
		set[slot] = true
		lf.written = append(lf.written, slot)
	}
	operand := func(mode uint16, field uint32) (slot int32, isConst, ok bool) {
		switch mode {
		case quickReg:
			slot = int32(field)
			return slot, false, int(field) < f.nvals && set[slot]
		case quickLocal:
			slot, ok = loc[field&0xffff]
			return slot, false, ok && set[slot] && int(field>>16) < f.nvals
		case quickConst:
			return int32(field & 0xffff), true, int(field>>16) < f.nvals
		}
		return 0, false, false
	}
	pc := k + m
	for pc < len(f.code) && f.quick[pc].op == opQuickBinary {
		q := &f.quick[pc]
		modes := q.nkill
		if modes>>4&3 != quickReg || int(q.a) >= f.nvals {
			return nil
		}
		op := fastOp{n: uint8(modes >> 8), bop: uint8(q.aux), dst: int32(q.a)}
		var ok bool
		if op.x, op.xc, ok = operand(modes&3, q.b); !ok {
			return nil
		}
		if op.y, op.yc, ok = operand(modes>>2&3, q.c); !ok {
			return nil
		}
		switch bytecode.BinaryOp(q.aux) {
		case bytecode.Add:
			op.gen = fAdd
		case bytecode.Subtract:
			op.gen = fSub
		case bytecode.Multiply:
			op.gen = fMul
		case bytecode.Modulo:
			op.gen = fMod
		case bytecode.BitAnd:
			op.gen = fAnd
		case bytecode.BitOr:
			op.gen = fOr
		case bytecode.BitXor:
			op.gen = fXor
		default:
			if !quickCompareOp(bytecode.BinaryOp(q.aux)) {
				return nil
			}
			op.gen = fCmp
		}
		op.code = op.gen
		lf.body = append(lf.body, op)
		lf.steps += int(op.n)
		set[op.dst] = true
		lf.written = append(lf.written, op.dst)
		pc += int(op.n)
	}
	if len(lf.body) == 0 || pc >= len(f.code) {
		return nil
	}
	if in := &f.code[pc]; f.quick[pc].op == bytecode.OpLoad && in.aux == 0 && in.nkill == 0 && int(in.a) < f.nvals {
		// return $c;
		slot, ok := loc[in.b]
		if !ok || !set[slot] {
			return nil
		}
		lf.load = slot
		set[int32(in.a)] = true
		lf.written = append(lf.written, int32(in.a))
		lf.steps++
		pc++
	}
	if pc >= len(f.code) {
		return nil
	}
	ret := &f.code[pc]
	if f.quick[pc].op != bytecode.OpReturn || ret.aux != 0 || int(ret.a) >= f.nvals || !set[int32(ret.a)] {
		return nil
	}
	if lf.load >= 0 && f.code[pc-1].a != ret.a {
		return nil
	}
	lf.ret = int32(ret.a)
	lf.steps++
	return lf
}

// leafBinary is the general path of runFast for the arithmetic and stored
// comparisons of a leaf: the result, or false where that path leaves the
// chain.
func leafBinary(op *fastOp, x, y *value, wide bool) (value, bool) {
	if x.kind != valueInt || y.kind != valueInt {
		fr, cond, kind, ok := numericBinary(bytecode.BinaryOp(op.bop), x, y)
		if !ok {
			return value{}, false
		}
		return value{kind: kind, boolean: cond, floating: fr}, true
	}
	i, j := x.integer, y.integer
	var r int64
	switch op.gen {
	case fAdd:
		r = i + j
		if (r > i) != (j > 0) {
			return value{}, false
		}
	case fSub:
		r = i - j
		if (r < i) != (j > 0) {
			return value{}, false
		}
	case fMul:
		var exact bool
		if r, exact = mulExact64(i, j); !exact {
			return value{}, false
		}
	case fMod:
		if j == 0 || j == -1 {
			return value{}, false
		}
		r = i % j
	case fAnd:
		r = i & j
	case fOr:
		r = i | j
	case fXor:
		r = i ^ j
	case fCmp:
		var cond bool
		switch bytecode.BinaryOp(op.bop) {
		case bytecode.Less:
			cond = i < j
		case bytecode.LessOrEqual:
			cond = i <= j
		case bytecode.Equal, bytecode.Identical:
			cond = i == j
		default:
			cond = i != j
		}
		return value{kind: valueBool, boolean: cond}, true
	default:
		return value{}, false
	}
	if !wide && (r < math.MinInt32 || r > math.MaxInt32) {
		return value{}, false
	}
	return value{kind: valueInt, integer: r}, true
}

// fastCallLeaf runs fCall for fastOther: the call of op's leaf with the
// arguments its Loads read, its result in the Call's destination. False
// leaves the chain at the first Load having changed nothing.
func (s *vmState) fastCallLeaf(win []value, op *fastOp) bool {
	f := s.frames[len(s.frames)-1]
	c := &f.fn.fastCalls[op.k]
	lf := c.leaf
	x := s.x
	// What push and the loop would check or do first.
	if x.stop.kind != endNormal || s.entering != nil || s.into.this != nil || s.into.scope != nil ||
		s.into.called != nil || s.into.closure != nil || s.into.via != 0 || s.into.internal || s.into.ctor {
		return false
	}
	if depth := len(x.frames) - 1 + len(s.frames); depth+1 > x.limits.depth || x.calls >= x.limits.callbacks {
		return false
	}
	if n := len(s.calls); n > 0 && s.calls[n-1].depth > len(s.frames) {
		return false
	}
	if s.done != nil {
		select {
		case <-s.done:
			return false
		default:
		}
	}
	if win[op.dst].kind >= valueArray {
		return false
	}
	top := s.vals.top
	if top+lf.nwin > len(s.vals.cur) {
		return false
	}
	// The slots past the stack's top are undefined (retSimple and pop
	// clear what they give back); fCall reads only slots it wrote and
	// clears them again before it returns.
	// Every argument is checked before the first is written: a refusal
	// must leave the free slots undefined, since push hands them out as
	// new windows without clearing them.
	for _, a := range c.args {
		if v := win[a].kind; v == valueUndefined || v >= valueArray {
			return false
		}
	}
	sc := s.vals.cur[top : top+lf.nwin : top+lf.nwin]
	for i, a := range c.args {
		sc[i] = win[a]
	}
	for _, st := range lf.stores {
		sc[st[1]] = sc[st[0]]
	}
	wide := s.h.width == 64
	consts := s.prog.consts
	ok := true
	for i := range lf.body {
		b := &lf.body[i]
		var xv, yv *value
		if b.xc {
			xv = &consts[b.x]
		} else {
			xv = &sc[b.x]
		}
		if b.yc {
			yv = &consts[b.y]
		} else {
			yv = &sc[b.y]
		}
		var r value
		if r, ok = leafBinary(b, xv, yv, wide); !ok {
			break
		}
		sc[b.dst] = r
	}
	var v value
	if ok {
		if lf.load >= 0 {
			sc[lf.ret] = sc[lf.load]
		}
		v = sc[lf.ret]
	}
	for _, w := range lf.written {
		if sc[w].kind == valueString {
			sc[w].text = ""
		}
		sc[w].kind, sc[w].boolean = valueUndefined, false
	}
	if !ok {
		return false
	}
	x.calls++
	if s.h.currentCalledScope != f.called {
		s.h.currentCalledScope = f.called
	}
	win[op.dst] = v
	return true
}
