package runtime

import (
	"math"
	"strconv"

	"github.com/HazelnutParadise/phego/internal/bytecode"
	"github.com/HazelnutParadise/phego/internal/phpname"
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
	// number of arguments a call passes; ncap the closure's use variables
	// (0 for a plain function).
	steps, params, ncap int
	// closure marks the body of a closure, which only a Closure object
	// enters (fastCallClosure); method the body of a method that is not
	// static, which only a method call on an object enters
	// (fastCallMethod). A method's body may read and write declared
	// properties of $this (lfGet, lfSet).
	closure, method bool
}

// lfGet and lfSet are the gen of a method leaf's [This] PropGet and
// [This] PropSet: k is the instruction's inline cache, dst the temporary
// lfGet reads into, x (xc) the value lfSet writes. They are outside the
// fastOp codes, which leafBinary dispatches on.
const (
	lfGet uint8 = 0xf0 + iota
	lfSet
)

// leafWrites bounds the property writes of a method leaf, which
// fastCallMethod holds back until its body has run.
const leafWrites = 4

// A leafRef names where a leaf's value lives during fCall: argument i of
// the call (the caller's variable its Load reads) as -(i+1), use variable
// j of a closure as -(params+j+1), or temporary t (0 <= t < leafTemps) as
// t.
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
// slots of the variables its Loads send as the arguments. For the call of
// a closure in a variable ($f($i): Load, InitMethod of the callable,
// Pushes, Checkpoint, CallPending), leaf is nil, fn is the slot of that
// variable and steps the callee's instruction count the fastOp's step
// count was built for: the closure found at run time must be a leaf of
// that many steps (fastCallClosure).
type fastCall struct {
	leaf  *vmLeaf
	args  []int32
	fn    int32
	steps int
	// cache is the InitMethod's inline cache of a method call by a
	// constant name (fastCallMethod); 0 for the call of a closure.
	cache uint32
}

// leafOf decides whether f is a leaf and describes it. It reads f.quick, so
// it runs after quicken.
func leafOf(f *vmFunction) *vmLeaf {
	// A closure's body may run with an object bound when it does not use
	// $this: the leaf reads none.
	method := !f.noThis && !f.closure
	if f.unsupported != "" || f.generator || f.byRef || !f.noThis && f.closure && f.usesThis ||
		f.handlers != nil || f.variadic || f.anyByRef || f.typed || f.returnType != "" ||
		f.params == 0 || f.required > f.params || len(f.quick) == 0 || &f.quick[0] == &f.code[0] ||
		f.nvals+f.locals > math.MaxInt32/2 || len(f.captures) > math.MaxInt32/4 || !f.closure && len(f.captures) > 0 {
		return nil
	}
	pro := &f.quick[0]
	if pro.op != opQuickPrologue {
		return nil
	}
	k, m := int(pro.a), int(pro.b)
	lf := &vmLeaf{steps: k + m, params: f.params, ncap: len(f.captures), closure: f.closure, method: method}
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
	// The call binds the use variables captured by value before the
	// prologue runs (bindCaptures); one captured by reference holds a
	// reference, which the leaf does not read.
	for j, c := range f.captures {
		if c.local < 0 || int(c.local) >= f.locals {
			return nil
		}
		if !c.byRef {
			ref[int32(f.nvals)+c.local] = -int32(f.params+j) - 1
		}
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
		// temp is the temporary register r's value lives in from here.
		temp := func(r uint32) (int32, bool) {
			t, ok := temps[int32(r)]
			if !ok {
				if len(temps) == leafTemps {
					return 0, false
				}
				t = int32(len(temps))
				temps[int32(r)] = t
			}
			ref[int32(r)] = t
			delete(constOf, int32(r))
			return t, true
		}
		if in := &f.code[pc]; method && f.quick[pc].op == bytecode.OpLoad && in.op == bytecode.OpLoad && in.aux == 0 && in.nkill == 0 &&
			int(in.a) < f.nvals && pc+1 < len(f.code) && f.quick[pc+1].op != bytecode.OpReturn {
			// A Load of a variable into a register that a later operation
			// of a method's body reads, as $this->n = $x.
			slot, found := loc[in.b]
			r, ok := ref[slot]
			if !found || !ok {
				return nil
			}
			ref[int32(in.a)] = r
			delete(constOf, int32(in.a))
			lf.steps++
			pc++
			continue
		}
		if qo := f.quick[pc].op; method && (qo == opQuickThisGet || qo == opQuickThisSet) && pc+1 < len(f.code) {
			// [This] PropGet into a register, or [This] PropSet of a
			// register: a declared property of $this through the
			// PropGet's or PropSet's inline cache, as quickThisGet and
			// quickThisSet take it.
			this, prop := &f.code[pc], &f.code[pc+1]
			if this.op != bytecode.OpThis || this.aux != 0 || this.nkill != 0 || prop.cache == 0 {
				return nil
			}
			op := fastOp{n: 2, k: int64(prop.cache)}
			if qo == opQuickThisGet {
				if prop.op != bytecode.OpPropGet || prop.b != this.a || int(prop.a) >= f.nvals {
					return nil
				}
				killed(prop)
				t, ok := temp(prop.a)
				if !ok {
					return nil
				}
				op.gen, op.dst = lfGet, t
			} else {
				if prop.op != bytecode.OpPropSet || prop.a != this.a || bytecode.AuxMemberMode(prop.aux) != 0 || lf.writes() == leafWrites {
					return nil
				}
				var ok bool
				if op.x, op.xc, ok = operand(quickReg, prop.c); !ok {
					return nil
				}
				killed(prop)
				op.gen = lfSet
			}
			op.code = op.gen
			lf.body = append(lf.body, op)
			lf.steps += 2
			pc += 2
			continue
		}
		if in := &f.code[pc]; f.quick[pc].op == bytecode.OpBinary && in.op == bytecode.OpBinary {
			// A Binary of two registers that quicken left alone, as in
			// $this->n + $x * $this->step.
			if int(in.a) >= f.nvals {
				return nil
			}
			op := fastOp{n: 1, bop: uint8(in.aux)}
			var ok bool
			if op.x, op.xc, ok = operand(quickReg, in.b); !ok {
				return nil
			}
			if op.y, op.yc, ok = operand(quickReg, in.c); !ok {
				return nil
			}
			if op.gen = leafGen(bytecode.BinaryOp(in.aux)); op.gen == 0 {
				return nil
			}
			op.code = op.gen
			killed(in)
			if op.dst, ok = temp(in.a); !ok {
				return nil
			}
			lf.body = append(lf.body, op)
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
		if op.gen = leafGen(bytecode.BinaryOp(q.aux)); op.gen == 0 {
			return nil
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

// leafGen is the fastOp code of a leaf's Binary op, or 0 where a leaf has
// none.
func leafGen(op bytecode.BinaryOp) uint8 {
	switch op {
	case bytecode.Add:
		return fAdd
	case bytecode.Subtract:
		return fSub
	case bytecode.Multiply:
		return fMul
	case bytecode.Modulo:
		return fMod
	case bytecode.BitAnd:
		return fAnd
	case bytecode.BitOr:
		return fOr
	case bytecode.BitXor:
		return fXor
	}
	if quickCompareOp(op) {
		return fCmp
	}
	return 0
}

// writes counts lf's property writes.
func (lf *vmLeaf) writes() int {
	n := 0
	for i := range lf.body {
		if lf.body[i].gen == lfSet {
			n++
		}
	}
	return n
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
	c := &s.prog.fastCalls[op.k]
	lf := c.leaf
	if lf == nil {
		if c.cache != 0 {
			return s.fastCallMethod(win, op, c)
		}
		return s.fastCallClosure(win, op, c)
	}
	f := s.frames[len(s.frames)-1]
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

// leafEnters reports whether the call fCall makes would enter its callee
// on the plain path, checking what push and the loop would check or do
// first, and that the arguments are values the leaf reads as they are.
func (s *vmState) leafEnters(win []value, op *fastOp, c *fastCall) bool {
	x := s.x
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
	return true
}

// runLeaf runs lf's body on the arguments in the window slots args and the
// use variables caps, and makes the call's last effects: it counts the
// call, leaves the caller's called scope current and writes the result to
// window slot dst. False, before any of that, where the plain call has to
// make it.
func (s *vmState) runLeaf(win []value, lf *vmLeaf, args []int32, caps []value, dst int32) bool {
	var tmp [leafTemps]value
	np := int32(len(args))
	at := func(r int32) *value {
		if r >= 0 {
			return &tmp[r]
		}
		if i := -r - 1; i < np {
			return &win[args[i]]
		}
		return &caps[-r-1-np]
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
	s.x.calls++
	if f := s.frames[len(s.frames)-1]; s.h.currentCalledScope != f.called {
		s.h.currentCalledScope = f.called
	}
	win[dst] = *at(lf.ret)
	return true
}

// fastCallClosure runs the fCall of a closure in a variable: the leaf of
// the closure that variable holds, called with its use variables captured
// by value, as InitMethod of the callable, the Pushes, the Checkpoint and
// CallPending would call it. What a frame of the closure adds to the call
// of a function, and how this keeps it:
//   - the closure: the Load takes an owner of it and the InitMethod's kill
//     list drops it again; the call holds it and the return drops it
//     again. That leaves its count as it was and buffers it as a possible
//     cycle root (heap.release), which fastCallClosure does once the call
//     is made. A closure of another heap or of a closed one, which
//     release would treat apart, takes the plain path.
//   - an object bound to the closure: the call holds it and the return
//     drops it, which buffers it too; such a closure takes the plain path.
//   - the use variables: bindCaptures copies each captured value into the
//     closure's local before the prologue. One that is undefined (an
//     implicit capture of an undefined variable, whose read would warn),
//     an array, object or reference takes the plain path.
//   - a closure of a magic or a native method, or one Closure::fromCallable
//     made of a function (fake), enters some other way: plain path.
//   - the callee is known only at run time, and the fastOp charges the
//     steps of a callee of c.steps instructions; a closure of another
//     length, or with another number of parameters than the call sends,
//     takes the plain path.
func (s *vmState) fastCallClosure(win []value, op *fastOp, c *fastCall) bool {
	v := win[c.fn]
	if v.kind != valueObject {
		return false
	}
	o := v.object
	cd := o.closure
	if cd == nil || cd.fake || cd.native != 0 || cd.magic != "" || cd.this != nil || cd.fn == nil {
		return false
	}
	fi := cd.fn.index
	if fi < 0 || fi >= len(s.prog.leaves) || cd.fn != &s.prog.funcs[fi] {
		return false
	}
	lf := s.prog.leaves[fi]
	if lf == nil || !lf.closure || lf.params != len(c.args) || lf.steps != c.steps || len(cd.captures) != lf.ncap {
		return false
	}
	for _, cv := range cd.captures {
		if cv.kind == valueUndefined || cv.kind >= valueArray {
			return false
		}
	}
	h := s.h
	if h.closed || !h.owned(&v) {
		return false
	}
	if !s.leafEnters(win, op, c) || !s.runLeaf(win, lf, c.args, cd.captures, op.dst) {
		return false
	}
	if o != h.rootedObject {
		h.possibleRoot(o)
		h.rootedObject = o
	}
	return true
}

// fastCallMethod runs the fCall of a method call by a constant name,
// $o->m($i): the leaf of the method that the InitMethod's inline cache
// resolves for the object's class and the caller's scope, as InitMethod,
// the Pushes, the Checkpoint and CallPending would call it. What the
// method call adds to the call of a function, and how this keeps it:
//   - the method: only a hit of the InitMethod's cache, which the plain
//     InitMethod filled after resolving and checking the method for that
//     class and scope, and which it would use itself (initMethod). A miss,
//     or a method that is static, abstract, native or not of this program,
//     takes the plain path, which fills the cache.
//   - the object: the Load takes an owner of it and the InitMethod's kill
//     list drops it again; the call holds it as $this and the return drops
//     it again, and each [This] PropGet or PropSet of the body takes and
//     drops it too. That leaves its count as it was and buffers it as a
//     possible cycle root (heap.release), which fastCallMethod does once
//     the call is made. An object of another heap or of a closed one, or a
//     lazy one, takes the plain path.
//   - the properties: each lfGet and lfSet checks its own inline cache
//     against the object's class and the method's scope, and what the
//     property holds, as quickThisGet and quickThisSet do; anything else
//     takes the plain path. The writes are held back until the body has
//     run, with each read of a property already written reading the held
//     value, so that a refusal after a write leaves nothing written.
//   - the callee is known only at run time, and the fastOp charges the
//     steps of a callee of c.steps instructions; a method of another
//     length, or with another number of parameters than the call sends,
//     takes the plain path.
func (s *vmState) fastCallMethod(win []value, op *fastOp, c *fastCall) bool {
	v := win[c.fn]
	if v.kind != valueObject || s.caches == nil {
		return false
	}
	o, h := v.object, s.h
	if h.closed || o.lazy != nil || o.props == nil || !h.owned(&v) {
		return false
	}
	mc := &s.caches[c.cache-1]
	m := mc.method
	if m == nil || mc.class != o.class || mc.scope != s.frames[len(s.frames)-1].scope ||
		m.static || m.abstract || m.call == nil || m.native != 0 || m.fn <= 0 || int(m.fn) > len(s.prog.leaves) {
		return false
	}
	lf := s.prog.leaves[m.fn-1]
	if lf == nil || !lf.method || lf.params != len(c.args) || lf.steps != c.steps {
		return false
	}
	if !s.leafEnters(win, op, c) || !s.runMethodLeaf(win, lf, c.args, o, m.owner, op.dst) {
		return false
	}
	if o != h.rootedObject {
		h.possibleRoot(o)
		h.rootedObject = o
	}
	return true
}

// runMethodLeaf is runLeaf for the body of a method on o in scope: its
// lfGet and lfSet, with the writes held back to the end.
func (s *vmState) runMethodLeaf(win []value, lf *vmLeaf, args []int32, o *object, scope *class, dst int32) bool {
	var tmp [leafTemps]value
	var held [leafWrites]struct {
		slot int32
		v    value
	}
	nh := 0
	at := func(r int32) *value {
		if r >= 0 {
			return &tmp[r]
		}
		return &win[args[-r-1]]
	}
	// current is what the property in slot holds at this point of the body.
	current := func(slot int32) value {
		for j := nh - 1; j >= 0; j-- {
			if held[j].slot == slot {
				return held[j].v
			}
		}
		return o.props.declared[slot]
	}
	wide := s.h.width == 64
	consts := s.prog.consts
	for i := range lf.body {
		b := &lf.body[i]
		var xv, yv *value
		if b.xc {
			xv = &consts[b.x]
		} else if b.gen != lfGet {
			xv = at(b.x)
		}
		switch b.gen {
		case lfGet:
			pc := &s.caches[b.k-1]
			if !pc.readable || pc.class != o.class || pc.scope != scope {
				return false
			}
			v := current(pc.slot)
			if v.kind == valueUndefined {
				return false
			}
			if v.kind == valueReference {
				v = v.ref.target
			}
			if v.kind >= valueArray {
				return false
			}
			tmp[b.dst] = v
			continue
		case lfSet:
			pc := &s.caches[b.k-1]
			if !pc.writable || pc.class != o.class || pc.scope != scope {
				return false
			}
			v := *xv
			if cur := current(pc.slot); v.kind == valueUndefined || v.kind >= valueArray ||
				cur.kind == valueUndefined || cur.kind >= valueArray || pc.typ != "" && !vmTypeAccepts(pc.typ, v) {
				return false
			}
			held[nh].slot, held[nh].v = pc.slot, v
			nh++
			continue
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
	for j := 0; j < nh; j++ {
		o.props.declared[held[j].slot] = held[j].v
	}
	s.x.calls++
	if f := s.frames[len(s.frames)-1]; s.h.currentCalledScope != f.called {
		s.h.currentCalledScope = f.called
	}
	win[dst] = *at(lf.ret)
	return true
}

// methodLeafSteps maps a method name, folded, and a number of parameters
// to the step count of the first method leaf of that name with that many:
// the callee a method call by that name is built for (closureCall). A
// method of the same name and arity but another length takes the plain
// path at such a call.
func methodLeafSteps(funcs []vmFunction, leaves []*vmLeaf) map[string]int {
	var m map[string]int
	for i, lf := range leaves {
		if lf == nil || !lf.method {
			continue
		}
		if m == nil {
			m = make(map[string]int)
		}
		key := methodStepsKey(funcs[i].name, lf.params)
		if _, ok := m[key]; !ok {
			m[key] = lf.steps
		}
	}
	return m
}

func methodStepsKey(name string, params int) string {
	return phpname.Lower(name) + "/" + strconv.Itoa(params)
}

// closureLeafSteps maps a number of parameters to the step count of the
// first closure leaf with that many: the callee a call of a closure in a
// variable is built for when its function creates no such closure itself
// (closureCall).
func closureLeafSteps(leaves []*vmLeaf) map[int]int {
	var m map[int]int
	for _, lf := range leaves {
		if lf == nil || !lf.closure {
			continue
		}
		if m == nil {
			m = make(map[int]int)
		}
		if _, ok := m[lf.params]; !ok {
			m[lf.params] = lf.steps
		}
	}
	return m
}

// closureStepsOf is stepsFor of closureCall in f: the step count of the
// first closure leaf with k parameters that f creates, or else of the
// program's first one (global). f's code is scanned once, on first use.
func closureStepsOf(f *vmFunction, leaves []*vmLeaf, global map[int]int) func(int) (int, bool) {
	var own map[int]int
	return func(k int) (int, bool) {
		if own == nil {
			own = make(map[int]int)
			for pc := range f.code {
				if in := &f.code[pc]; in.op == bytecode.OpClosure && int(in.b) < len(leaves) {
					if lf := leaves[in.b]; lf != nil && lf.closure {
						if _, ok := own[lf.params]; !ok {
							own[lf.params] = lf.steps
						}
					}
				}
			}
		}
		if n, ok := own[k]; ok {
			return n, true
		}
		n, ok := global[k]
		return n, ok
	}
}

// closureCall decodes, for buildFast, the call of a closure in a variable
// at pc: Load $f, InitMethod of the callable it kills, k by-value Pushes
// of variables, Checkpoint and CallPending into a register. The closure is
// found at run time (fastCallClosure); the fastOp charges the steps of the
// callee stepsFor(k) gives (closureStepsOf).
func (f *vmFunction) closureCall(pc int, stepsFor func(*vmInstr, int) (int, bool), calls *[]fastCall, op *fastOp,
	local func(uint32) (int32, bool), temp func(uint32) bool) bool {
	load := &f.code[pc]
	if f.quick[pc].op != bytecode.OpLoad || load.aux != 0 || load.nkill != 0 || pc+1 >= len(f.code) {
		return false
	}
	init := &f.code[pc+1]
	// InitMethod of the callable, or a method call by a constant name
	// that has its inline cache (fastCallMethod).
	callable := init.aux == bytecode.InitCallable
	if f.quick[pc+1].op != bytecode.OpInitMethod || !callable && (init.aux != 0 || init.cache == 0) || init.a != load.a ||
		init.nkill != 1 || f.kills[init.kill] != load.a {
		return false
	}
	var args []int32
	i := pc + 2
	for ; i < len(f.code) && f.code[i].op == bytecode.OpPush; i++ {
		push := &f.code[i]
		if f.quick[i].op != bytecode.OpPush || push.b != 0 || push.aux != vmPushAuto || push.nkill != 0 {
			return false
		}
		slot, ok := local(push.a)
		if !ok {
			return false
		}
		args = append(args, slot)
	}
	k := len(args)
	if k == 0 || i+1 >= len(f.code) {
		return false
	}
	cp, call := &f.code[i], &f.code[i+1]
	if f.quick[i].op != bytecode.OpCheckpoint || cp.nkill != 0 ||
		f.quick[i+1].op != bytecode.OpCallPending || call.aux != 0 || call.nkill != 0 {
		return false
	}
	steps, ok := stepsFor(init, k)
	if !ok {
		return false
	}
	n, npc := k+4+steps, i+2
	// A Drop of the result, as `$o->m($i);` makes, folds in: the leaf's
	// result is a scalar, which the Drop's kill releases nothing of.
	if d := npc; d < len(f.code) && f.code[d].op == bytecode.OpDrop && f.quick[d].op == bytecode.OpDrop &&
		f.code[d].a == call.a && f.code[d].aux == 0 && f.code[d].nkill == 1 && f.kills[f.code[d].kill] == call.a {
		n, npc = n+1, npc+1
	}
	fn, ok := local(load.b)
	if !ok || n > math.MaxUint8 || !temp(load.a) || !temp(call.a) {
		return false
	}
	c := fastCall{args: args, fn: fn, steps: steps}
	if !callable {
		c.cache = init.cache
	}
	*calls = append(*calls, c)
	op.code, op.n, op.dst, op.k, op.npc = fCall, uint8(n), int32(call.a), int64(len(*calls)-1), int32(npc)
	return true
}

// plainAt is the instruction the loop runs at the chain entry e (at pc)
// after the chain left there on an operand check: the plain instruction,
// or, at an fCall's entry (e.c set by buildFast), the quickened call.
func (f *vmFrame) plainAt(e *vmInstr, pc int) *vmInstr {
	if e.c != 0 {
		return &f.fn.quickBase[pc]
	}
	return &f.fn.code[pc]
}
