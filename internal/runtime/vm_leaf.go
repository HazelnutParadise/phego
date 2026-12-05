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
// The chain then makes the call without a frame (fCall): the callee's
// operations read the caller's variables the arguments come from and keep
// their results in a few temporaries on the Go stack, and the result goes
// to the Call's destination. leafOf resolves, once, which argument or
// temporary each operand names at its point in the body, so nothing is
// copied in and nothing is left behind to clear.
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
//     information takes the plain path at the first Load, having changed
//     nothing.
type vmLeaf struct {
	// body is the callee's arithmetic as fastOps; only code, gen, bop, xc,
	// yc, x, y and dst are used. An operand that is not a constant (xc,
	// yc) and dst are leafRefs.
	body []fastOp
	ret  int32 // the leafRef the Return returns
	// steps counts the callee's instructions the call runs; params is the
	// number of arguments a call passes.
	steps, params int
}

// A leafRef names where a leaf's value lives during fCall: argument i of
// the call (the caller's variable its Load reads) as -(i+1), or temporary
// t (0 <= t < leafTemps) as t.
const leafTemps = 4

// leafMiss is how an fCall's refusals went in one run. An fCall that its
// loop sends down the plain path round after round would cost that loop
// an entry to the chain and the checks of fastCallLeaf on every round, on
// top of the plain call: before batch four such a loop never entered the
// chain. A run turns the fCall off when leafStreak refusals come each
// within leafGap steps of the previous one. From then on the fCall ends
// the chain without trying the leaf, as the Call ended it before batch
// four, and the rest of the chain keeps its fast path. (Declining the
// entries of every cycle that reaches it instead cost the loop the fast
// path of its other operations: run 47533387746 measured that version
// 9.7% to 12.6% slower than main on such a loop.) Refusals that come further apart, as in a loop whose
// values are mostly numbers, keep it on. The state belongs to the run's
// vmState and is never shared.
type leafMiss struct {
	last   int64 // the steps count at the last refusal
	streak int32
	off    bool
}

const (
	leafStreak = 8
	leafGap    = 4096
)

// leafRefused records that fCall k took the plain path.
func (s *vmState) leafRefused(k int64) {
	if s.leafMiss == nil {
		s.leafMiss = make([]leafMiss, len(s.prog.fastCalls))
	}
	m := &s.leafMiss[k]
	if m.streak > 0 && s.steps-m.last <= leafGap {
		m.streak++
	} else {
		m.streak = 1
	}
	m.last = s.steps
	if m.streak >= leafStreak && !m.off {
		m.off = true
		if leafTurnedOff != nil {
			leafTurnedOff()
		}
	}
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
	lf := &vmLeaf{steps: k + m, params: f.params}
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
	// ref is the leafRef each window slot (registers, then variables) holds
	// at the current point of the straight-line body. A slot it lacks would
	// be undefined in the plain run (which warns), or was killed.
	ref := make(map[int32]int32)
	for i := 0; i < f.params; i++ {
		ref[int32(i)] = -int32(i) - 1
	}
	// constOf is the constant a register holds after a plain Const of the
	// body: `return $a * 2;` loads the 2 before the $a its Binary fuses.
	constOf := make(map[int32]int32)
	killed := func(in *vmInstr) {
		for _, r := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
			delete(ref, int32(r))
			delete(constOf, int32(r))
		}
	}
	for i := k; i < k+m; i++ {
		in := &f.code[i]
		slot, ok := loc[in.a]
		r, set := ref[int32(in.b)]
		if !ok || !set || int(in.b) >= f.params {
			return nil
		}
		killed(in)
		ref[slot] = r
	}
	operand := func(mode uint16, field uint32) (r int32, isConst, ok bool) {
		switch mode {
		case quickReg:
			if c, isC := constOf[int32(field)]; isC {
				return c, true, int(field) < f.nvals
			}
			r, ok = ref[int32(field)]
			return r, false, ok && int(field) < f.nvals
		case quickLocal:
			slot, found := loc[field&0xffff]
			r, ok = ref[slot]
			return r, false, found && ok && int(field>>16) < f.nvals
		case quickConst:
			return int32(field & 0xffff), true, int(field>>16) < f.nvals
		}
		return 0, false, false
	}
	temps := make(map[int32]int32) // register -> its temporary
	pc := k + m
	for pc < len(f.code) {
		if in := &f.code[pc]; f.quick[pc].op == bytecode.OpConst && in.op == bytecode.OpConst {
			if int(in.a) >= f.nvals {
				return nil
			}
			delete(ref, int32(in.a))
			killed(in)
			constOf[int32(in.a)] = int32(in.b)
			lf.steps++
			pc++
			continue
		}
		if f.quick[pc].op != opQuickBinary {
			break
		}
		q := &f.quick[pc]
		modes := q.nkill
		if modes>>4&3 != quickReg || int(q.a) >= f.nvals {
			return nil
		}
		op := fastOp{n: uint8(modes >> 8), bop: uint8(q.aux)}
		if op.n == 0 || pc+int(op.n) > len(f.code) {
			return nil
		}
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
		for i := pc; i < pc+int(op.n); i++ {
			killed(&f.code[i])
		}
		t, ok := temps[int32(q.a)]
		if !ok {
			if len(temps) == leafTemps {
				return nil
			}
			t = int32(len(temps))
			temps[int32(q.a)] = t
		}
		op.dst = t
		ref[int32(q.a)] = t
		delete(constOf, int32(q.a))
		lf.body = append(lf.body, op)
		lf.steps += int(op.n)
		pc += int(op.n)
	}
	if len(lf.body) == 0 || pc >= len(f.code) {
		return nil
	}
	if in := &f.code[pc]; f.quick[pc].op == bytecode.OpLoad && in.aux == 0 && in.nkill == 0 && int(in.a) < f.nvals {
		// return $c;
		slot, found := loc[in.b]
		r, ok := ref[slot]
		if !found || !ok {
			return nil
		}
		ref[int32(in.a)] = r
		delete(constOf, int32(in.a))
		lf.steps++
		pc++
	}
	if pc >= len(f.code) {
		return nil
	}
	ret := &f.code[pc]
	r, ok := ref[int32(ret.a)]
	if f.quick[pc].op != bytecode.OpReturn || ret.aux != 0 || int(ret.a) >= f.nvals || !ok {
		return nil
	}
	lf.ret = r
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
	c := &s.prog.fastCalls[op.k]
	lf := c.leaf
	x := s.x
	// What push and the loop would check or do first.
	if s.stopped() || s.entering != nil || s.into.this != nil || s.into.scope != nil ||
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
	// An undefined argument warns at its Load and an array or object is
	// retained by the parameter: the plain call does both.
	for _, a := range c.args {
		if v := win[a].kind; v == valueUndefined || v >= valueArray {
			return false
		}
	}
	var tmp [leafTemps]value
	at := func(r int32) *value {
		if r < 0 {
			return &win[c.args[-r-1]]
		}
		return &tmp[r]
	}
	wide := s.h.width == 64
	consts := s.prog.consts
	for i := range lf.body {
		b := &lf.body[i]
		var xv, yv *value
		if b.xc {
			xv = &consts[b.x]
		} else {
			xv = at(b.x)
		}
		if b.yc {
			yv = &consts[b.y]
		} else {
			yv = at(b.y)
		}
		r, ok := leafBinary(b, xv, yv, wide)
		if !ok {
			return false
		}
		tmp[b.dst] = r
	}
	x.calls++
	if s.h.currentCalledScope != f.called {
		s.h.currentCalledScope = f.called
	}
	win[op.dst] = *at(lf.ret)
	return true
}

// plainAt is the instruction the loop runs at the chain entry e (at pc)
// after the chain left there on an operand check: the plain instruction,
// or, at an fCall's entry (e.c set by buildFast), the quickened call.
func (f *vmFrame) plainAt(e *vmInstr, pc int) *vmInstr {
	if e.c != 0 {
		return &f.fn.quickBase[pc]
	}
	return &f.code[pc]
}
