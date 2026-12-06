package runtime

import (
	"math"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// Integer functions (W-17 stage 9B, batch five; REQ-001, REQ-025, REQ-026).
//
// A call of a user function costs a frame: push, the windows, the
// prologue, retSimple and the dispatch of every instruction on boxed
// values. fib(17) of the recursion workload makes 5,167 such calls, and a
// function without a loop never reaches the fast chain.
//
// An integer function is a user function whose body only moves integers
// and booleans between its registers and variables, computes integer
// arithmetic and comparisons, branches, and calls integer functions with
// integer arguments. intFnsOf proves this once per Program with a type
// analysis over the format's instructions: every register and variable a
// reachable instruction reads holds an integer, or a boolean where a
// comparison put it, on every path to that instruction, and was written
// before. Such a body, given integer arguments, can do nothing PHP code
// observes but return its result: it writes no variable of its caller,
// reads no global, raises no warning (an undefined read is rejected by the
// analysis), throws nothing (an overflow or a division by zero is refused
// at run time, below) and runs no destructor (it holds no array, object or
// string).
//
// A Call of an integer function with integer arguments then runs the whole
// call tree in runInt: the format's instructions one for one, on int64
// slots in a stack of its own, without frames or boxing. The run either
// completes, and its effects are committed at once, or refuses, and
// nothing it did is kept: s.steps, s.next, x.calls and the caller's
// registers are written only on success. A refused call takes the plain
// path from its Call, which runs the same pure body again. Re-running it
// is unobservable, because a pure body depends only on its arguments.
//
// What a frame and the loop would have done that stays visible, and how
// runInt keeps it:
//   - steps: every instruction is charged one step, as the loop charges it.
//     Past the step limit runInt refuses, and the plain path stops at the
//     same step; the check also ends a body that never returns.
//   - the frames and calls limits: every call checks them before it enters
//     the callee, as push does; a call that would fail refuses the run, and
//     the plain path fails at the same call.
//   - cancellation: the loop polls after every Call has entered its callee,
//     after every Return has left it, at every backward Branch and Jump, at
//     Checkpoint, and every vmPollInterval steps. runInt looks at the
//     context at each of these points; when it is cancelled the run
//     refuses, and the plain path, run from the outer Call, sees the
//     cancellation at that Call's poll. A cancellation is therefore seen at
//     the same point or earlier, never later, and never skipped.
//   - the called scope (static::): the caller's, as after a plain return.
//   - integer overflow (which turns into a float), a division by zero, a
//     32-bit result outside int32 on the 32-bit profile, or an argument
//     that is not an integer: the run refuses.
//
// A run that refuses intStreak times in a row for one function stops
// trying it for the rest of the run (an overflow deep in a recursion would
// otherwise make every level try and re-run), and a run whose refused
// calls threw away more steps than it has made (plus intWasteFloor) stops
// trying runInt at all. The counters belong to the run's vmState.
type intFn struct {
	// code is the format's instructions one for one (op.n is 1); fast has
	// at the start of each run of instructions intFuse combines the
	// combined operation (op.n of them) and code's op elsewhere. tab holds
	// the slot lists fused operations name.
	code []intOp
	fast []intOp
	tab  []int32
	// A fused call skips the callee's prologue when it is only Locals and
	// the Stores of the parameters in order: it charges the prologue's
	// proN steps and writes argument i into slot argSlot[i] at once.
	proN    int32
	argSlot []int32
	size    int32 // registers and variables: the slots of one call
	params  int32
	index   int32
	// boolRet says the function returns a boolean (it returns an integer
	// otherwise).
	boolRet bool
}

// intOp is one instruction of an integer function. Slot operands index the
// call's slots: registers first, then variables.
type intOp struct {
	code  uint8
	bop   uint8
	flags uint8
	n     uint8 // the instructions the operation runs, each a step
	a, b  int32
	c     int32
	d, e  int32
	// The call of iFCall and iFBinCall: callee g, destination h, the Call's
	// pc m, arguments tab[d:d+e]; fSkip when it skips the prologue.
	g, h, m int32
	k       int64
}

// flags of the fused operations: an operand that is the constant k, and a
// Branch target at or before the Branch (a backward edge, which polls).
const (
	fXK uint8 = 1 << iota
	fYK
	fBackT
	fBackF
	fSkip
)

const (
	iNop    uint8 = iota // Local, Drop: only the step
	iCheck               // Checkpoint: poll
	iConst               // slot a = k
	iMove                // slot a = slot b
	iBin                 // slot a = slot b (bop) slot c
	iUn                  // slot a = (bop) slot b
	iBranch              // slot a != 0 ? pc b : pc c
	iJump                // pc a
	iPush                // send slot a
	iCall                // call intFns[b] with c arguments into slot a
	iRet                 // return slot a
	// Fused: x is slot b or k (fXK), y slot c or k (fYK).
	iFBin     // slot a = x (bop) y
	iFBr      // x (bop) y ? pc d : pc e
	iFRet     // return x (bop) y
	iFLRet    // return slot b
	iFCall    // call intFns[g] with the slots tab[d:d+e] into slot h
	iFBinCall // slot a = x (bop) y, then iFCall
	iFPro     // slot tab[d+2i] = slot tab[d+2i+1], i < c
)

// The operations of iBin.
const (
	ibAdd uint8 = iota
	ibSub
	ibMul
	ibMod
	ibAnd
	ibOr
	ibXor
	ibLess
	ibLessEq
	ibEq
	ibNe
	// iUn
	iuNeg
	iuNot
	iuBitNot
	iuPlus
)

// Types of the analysis. tBot is no information yet (a path not reached,
// or a callee whose return type is not known yet); tUndef a slot that may
// be unwritten; tBad one that may hold either type.
const (
	tBot uint8 = iota
	tInt
	tBool
	tUndef
	tBad
)

func tJoin(a, b uint8) uint8 {
	switch {
	case a == b:
		return a
	case a == tBot:
		return b
	case b == tBot:
		return a
	case a == tUndef || b == tUndef:
		return tUndef
	}
	return tBad
}

// intStreak is how many refusals in a row turn a function off for a run.
const intStreak = 8

// intWasteFloor is how many steps refused runInt calls may throw away
// beyond the steps the run has made before the run stops trying runInt.
const intWasteFloor = 1 << 16

// intRefused, when set by a test, is called each time runInt refuses a
// call, and intTaken each time it completes one. Tests set them before a
// run and clear them after it; production never sets them.
var intRefused, intTaken func()

// intAnalyzed, when set by a test, is called for each analysis intFnsOf
// runs.
var intAnalyzed func()

// intMaxPending bounds the arguments a body may have sent and not passed.
const intMaxPending = 64

// intFrame is a suspended caller in runInt.
type intFrame struct {
	fn   *intFn
	pc   int32
	base int32
	dest int32
}

// intCandidate reports whether function i may be an integer function at
// all, before its body is read.
func intCandidate(p *Program, i int) bool {
	f := &p.funcs[i]
	return i != p.entry && !p.memberFunc[i] && f.unsupported == "" && !f.closure && len(f.captures) == 0 &&
		!f.generator && !f.byRef && f.handlers == nil && !f.variadic && !f.anyByRef && !f.typed &&
		f.returnType == "" && f.noThis && f.required == f.params && len(f.code) > 0 &&
		len(f.code) < math.MaxInt32/2 && f.nvals+f.locals < math.MaxInt32/2 && f.params <= f.nvals
}

// intAnalyze runs the type analysis of function i with the return types
// ret of the functions it calls. It reports the type f returns, or false
// when f is not an integer function. strict rejects a read of tBot, which
// the fixed point of intFnsOf leaves only on paths that never return.
func intAnalyze(p *Program, i int, cand []bool, ret []uint8, strict bool) (uint8, bool) {
	f := &p.funcs[i]
	code := f.code
	nv := f.nvals
	// The prologue's Locals name the variables; no later instruction may.
	loc := make(map[uint32]int, 4)
	k := 0
	for k < len(code) && code[k].op == bytecode.OpLocal {
		in := &code[k]
		if int(in.b) >= f.locals || int(in.a) >= f.nlocs || in.nkill != 0 {
			return 0, false
		}
		if s, dup := loc[in.a]; dup && s != nv+int(in.b) {
			return 0, false
		}
		loc[in.a] = nv + int(in.b)
		k++
	}
	type state struct {
		t       []uint8
		pending int
	}
	states := make([]*state, len(code))
	entry := &state{t: make([]uint8, nv+f.locals)}
	for r := range entry.t {
		entry.t[r] = tUndef
	}
	for r := 0; r < f.params; r++ {
		entry.t[r] = tInt
	}
	states[0] = entry
	work := []int{0}
	queued := make([]bool, len(code))
	queued[0] = true
	result := tBot
	// flow joins st into the state at pc, queueing it when it changed.
	flow := func(pc int, st *state) bool {
		if pc < 0 || pc >= len(code) {
			return false
		}
		old := states[pc]
		if old == nil {
			states[pc] = &state{t: append([]uint8(nil), st.t...), pending: st.pending}
		} else {
			if old.pending != st.pending {
				return false
			}
			changed := false
			for r := range old.t {
				if j := tJoin(old.t[r], st.t[r]); j != old.t[r] {
					old.t[r], changed = j, true
				}
			}
			if !changed {
				return true
			}
		}
		if !queued[pc] {
			queued[pc] = true
			work = append(work, pc)
		}
		return true
	}
	readable := func(t uint8) bool {
		return t == tInt || t == tBool || t == tBot && !strict
	}
	for len(work) > 0 {
		pc := work[len(work)-1]
		work = work[:len(work)-1]
		queued[pc] = false
		in := &code[pc]
		st := &state{t: append([]uint8(nil), states[pc].t...), pending: states[pc].pending}
		t := st.t
		reg := func(r uint32) bool { return int(r) < nv }
		next := pc + 1
		switch in.op {
		case bytecode.OpLocal:
			if pc >= k {
				return 0, false
			}
		case bytecode.OpCheckpoint:
		case bytecode.OpConst:
			if !reg(in.a) || int(in.b) >= len(p.consts) {
				return 0, false
			}
			switch p.consts[in.b].kind {
			case valueInt:
				t[in.a] = tInt
			case valueBool:
				t[in.a] = tBool
			default:
				return 0, false
			}
		case bytecode.OpLoad:
			s, ok := loc[in.b]
			if !ok || in.aux != 0 || !reg(in.a) || !readable(t[s]) {
				return 0, false
			}
			t[in.a] = t[s]
		case bytecode.OpStore:
			s, ok := loc[in.a]
			if !ok || in.c != 0 || in.aux != 0 || !reg(in.b) || !readable(t[in.b]) {
				return 0, false
			}
			t[s] = t[in.b]
		case bytecode.OpMove:
			if in.aux != 0 || !reg(in.a) || !reg(in.b) || !readable(t[in.b]) {
				return 0, false
			}
			t[in.a] = t[in.b]
		case bytecode.OpDrop:
			if in.aux != 0 || !reg(in.a) {
				return 0, false
			}
			t[in.a] = tUndef
		case bytecode.OpBinary:
			if !reg(in.a) || !reg(in.b) || !reg(in.c) {
				return 0, false
			}
			x, y := t[in.b], t[in.c]
			if !(x == tInt || x == tBot && !strict) || !(y == tInt || y == tBot && !strict) {
				return 0, false
			}
			if _, ok := intBinOp(bytecode.BinaryOp(in.aux)); !ok {
				return 0, false
			}
			switch {
			case x == tBot || y == tBot:
				t[in.a] = tBot
			case quickCompareOp(bytecode.BinaryOp(in.aux)):
				t[in.a] = tBool
			default:
				t[in.a] = tInt
			}
		case bytecode.OpUnary:
			if !reg(in.a) || !reg(in.b) {
				return 0, false
			}
			v := t[in.b]
			switch bytecode.UnaryOp(in.aux) {
			case bytecode.Not:
				if !readable(v) {
					return 0, false
				}
				if v != tBot {
					v = tBool
				}
			case bytecode.Negate, bytecode.Plus, bytecode.BitNot:
				if !(v == tInt || v == tBot && !strict) {
					return 0, false
				}
			default:
				return 0, false
			}
			t[in.a] = v
		case bytecode.OpBranch:
			if !reg(in.a) || !readable(t[in.a]) {
				return 0, false
			}
			killAll(f, in, t)
			if !flow(int(in.b), st) || !flow(int(in.c), st) {
				return 0, false
			}
			continue
		case bytecode.OpJump:
			if !flow(int(in.a), st) {
				return 0, false
			}
			continue
		case bytecode.OpPush:
			if in.aux != 0 || in.b != 0 || !reg(in.a) || !(t[in.a] == tInt || t[in.a] == tBot && !strict) ||
				st.pending >= intMaxPending {
				return 0, false
			}
			st.pending++
		case bytecode.OpCall:
			g := int(in.b)
			if in.aux != 0 || in.nkill != 0 || !reg(in.a) || g >= len(cand) || !cand[g] ||
				int(in.c) != p.funcs[g].params || st.pending != int(in.c) {
				return 0, false
			}
			st.pending = 0
			if ret[g] == tBot && strict {
				return 0, false
			}
			t[in.a] = ret[g]
		case bytecode.OpReturn:
			if in.aux != 0 || !reg(in.a) || st.pending != 0 || !readable(t[in.a]) {
				return 0, false
			}
			if result = tJoin(result, t[in.a]); result == tBad || result == tUndef {
				return 0, false
			}
			continue
		default:
			return 0, false
		}
		killAll(f, in, t)
		if !flow(next, st) {
			return 0, false
		}
	}
	if strict && result == tBot {
		return 0, false
	}
	return result, true
}

// killAll marks the registers in's kill list undefined.
func killAll(f *vmFunction, in *vmInstr, t []uint8) {
	for _, r := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
		if int(r) < len(t) {
			t[r] = tUndef
		}
	}
}

// intBinOp is the iBin operation of a Binary, or false.
func intBinOp(op bytecode.BinaryOp) (uint8, bool) {
	switch op {
	case bytecode.Add:
		return ibAdd, true
	case bytecode.Subtract:
		return ibSub, true
	case bytecode.Multiply:
		return ibMul, true
	case bytecode.Modulo:
		return ibMod, true
	case bytecode.BitAnd:
		return ibAnd, true
	case bytecode.BitOr:
		return ibOr, true
	case bytecode.BitXor:
		return ibXor, true
	case bytecode.Less:
		return ibLess, true
	case bytecode.LessOrEqual:
		return ibLessEq, true
	case bytecode.Equal, bytecode.Identical:
		return ibEq, true
	case bytecode.NotEqual, bytecode.NotIdentical:
		return ibNe, true
	}
	return 0, false
}

// intFnsOf finds the program's integer functions and compiles them. The
// result is indexed by function and nil where there are none.
func intFnsOf(p *Program) []*intFn {
	n := len(p.funcs)
	cand := make([]bool, n)
	ret := make([]uint8, n)
	any := false
	for i := range p.funcs {
		cand[i] = intCandidate(p, i)
		any = any || cand[i]
	}
	if !any {
		return nil
	}
	// Function i's analysis reads only the candidacy and return type of
	// the functions it calls, so when either changes for g only g's
	// callers run again: each function is analysed a bounded number of
	// times (its return type grows from tBot at most twice and its
	// candidacy changes once), not once per round of the whole program.
	callers := make([][]int32, n)
	for i := range cand {
		if !cand[i] {
			continue
		}
		code := p.funcs[i].code
		for pc := range code {
			if in := &code[pc]; in.op == bytecode.OpCall && int(in.b) < n && cand[in.b] {
				callers[in.b] = append(callers[in.b], int32(i))
			}
		}
	}
	work := make([]int32, 0, n)
	queued := make([]bool, n)
	fill := func() {
		for i := range cand {
			if cand[i] {
				work, queued[i] = append(work, int32(i)), true
			}
		}
	}
	wake := func(g int) {
		for _, c := range callers[g] {
			if cand[c] && !queued[c] {
				work, queued[c] = append(work, c), true
			}
		}
	}
	// The return types grow from tBot and a candidate only ever stops
	// being one, so both passes end.
	for _, strict := range []bool{false, true} {
		fill()
		for len(work) > 0 {
			i := int(work[len(work)-1])
			work = work[:len(work)-1]
			queued[i] = false
			if !cand[i] {
				continue
			}
			if intAnalyzed != nil {
				intAnalyzed()
			}
			r, ok := intAnalyze(p, i, cand, ret, strict)
			switch {
			case !ok:
				cand[i] = false
				wake(i)
			case !strict && r != ret[i]:
				ret[i] = r
				wake(i)
			}
		}
	}
	fns := make([]*intFn, n)
	found := false
	for i := range cand {
		if !cand[i] {
			continue
		}
		found = true
		f := &p.funcs[i]
		loc := make(map[uint32]int32)
		for pc := 0; pc < len(f.code) && f.code[pc].op == bytecode.OpLocal; pc++ {
			loc[f.code[pc].a] = int32(f.nvals) + int32(f.code[pc].b)
		}
		t := &intFn{size: int32(f.nvals + f.locals), params: int32(f.params), index: int32(i), boolRet: ret[i] == tBool}
		t.code = make([]intOp, len(f.code))
		for pc := range f.code {
			in := &f.code[pc]
			op := &t.code[pc]
			op.n = 1
			switch in.op {
			case bytecode.OpLocal, bytecode.OpDrop:
				op.code = iNop
			case bytecode.OpCheckpoint:
				op.code = iCheck
			case bytecode.OpConst:
				c := &p.consts[in.b]
				op.code, op.a = iConst, int32(in.a)
				if c.kind == valueInt {
					op.k = c.integer
				} else if c.boolean {
					op.k = 1
				}
			case bytecode.OpLoad:
				op.code, op.a, op.b = iMove, int32(in.a), loc[in.b]
			case bytecode.OpStore:
				op.code, op.a, op.b = iMove, loc[in.a], int32(in.b)
			case bytecode.OpMove:
				op.code, op.a, op.b = iMove, int32(in.a), int32(in.b)
			case bytecode.OpBinary:
				op.code, op.a, op.b, op.c = iBin, int32(in.a), int32(in.b), int32(in.c)
				op.bop, _ = intBinOp(bytecode.BinaryOp(in.aux))
			case bytecode.OpUnary:
				op.code, op.a, op.b = iUn, int32(in.a), int32(in.b)
				switch bytecode.UnaryOp(in.aux) {
				case bytecode.Negate:
					op.bop = iuNeg
				case bytecode.Not:
					op.bop = iuNot
				case bytecode.BitNot:
					op.bop = iuBitNot
				default:
					op.bop = iuPlus
				}
			case bytecode.OpBranch:
				op.code, op.a, op.b, op.c = iBranch, int32(in.a), int32(in.b), int32(in.c)
			case bytecode.OpJump:
				op.code, op.a = iJump, int32(in.a)
			case bytecode.OpPush:
				op.code, op.a = iPush, int32(in.a)
			case bytecode.OpCall:
				op.code, op.a, op.b, op.c = iCall, int32(in.a), int32(in.b), int32(in.c)
			case bytecode.OpReturn:
				op.code, op.a = iRet, int32(in.a)
			default:
				// Not reached: the analysis accepted only the above, and an
				// unreachable instruction has no state to accept it with.
				op.code = iNop
			}
		}
		fns[i] = t
	}
	if !found {
		return nil
	}
	// The prologues, which the fused calls of every function read.
	for i, t := range fns {
		if t != nil {
			intPrologue(&p.funcs[i], t)
		}
	}
	for i, t := range fns {
		if t != nil {
			intFuse(&p.funcs[i], t, fns)
		}
	}
	return fns
}

// callInt runs the Call in (of the top frame f) through runInt. False
// means it changed nothing and the plain path makes the call.
func (s *vmState) callInt(t *intFn, f *vmFrame, in *vmInstr) bool {
	argc := int(in.c)
	if argc != int(t.params) || in.nkill != 0 || len(s.args) < argc || int(in.a) >= len(f.regs) ||
		f.regs[in.a].kind >= valueArray {
		return false
	}
	// What push and the loop would check or do first.
	if s.stopped() || s.entering != nil || s.into.this != nil || s.into.scope != nil ||
		s.into.called != nil || s.into.closure != nil || s.into.via != 0 || s.into.internal || s.into.ctor {
		return false
	}
	if n := len(s.calls); n > 0 && s.calls[n-1].depth > len(s.frames) {
		return false
	}
	// A refused call tree runs again on the plain path, whose calls of
	// integer functions try runInt again: refusals nested in a recursion
	// would make the work grow with the square of its depth. Once the
	// thrown-away steps pass the steps the run has made, plus
	// intWasteFloor, the run stops trying; it then does at most about
	// twice the plain path's work.
	if s.intWaste > s.steps+intWasteFloor {
		return false
	}
	if s.intMiss != nil && s.intMiss[t.index] >= intStreak {
		return false
	}
	args := s.args[len(s.args)-argc:]
	for i := range args {
		if args[i].kind != valueInt {
			return false
		}
	}
	r, ok := s.runInt(t, args)
	if !ok {
		if s.intMiss == nil {
			s.intMiss = make([]uint8, len(s.prog.intFns))
		}
		s.intMiss[t.index]++
		if intRefused != nil {
			intRefused()
		}
		return false
	}
	if intTaken != nil {
		intTaken()
	}
	if s.intMiss != nil {
		s.intMiss[t.index] = 0
	}
	s.args = s.args[:len(s.args)-argc]
	if s.h.currentCalledScope != f.called {
		s.h.currentCalledScope = f.called
	}
	if t.boolRet {
		f.regs[in.a] = value{kind: valueBool, boolean: r != 0}
	} else {
		f.regs[in.a] = value{kind: valueInt, integer: r}
	}
	return true
}

// intPrologue sets t.proN and t.argSlot when f's prologue is its Locals
// followed by one Store of each parameter register, in order.
func intPrologue(f *vmFunction, t *intFn) {
	code := f.code
	loc := make(map[uint32]int32)
	k := 0
	for k < len(code) && code[k].op == bytecode.OpLocal {
		loc[code[k].a] = int32(f.nvals) + int32(code[k].b)
		k++
	}
	if f.params == 0 || k+f.params > len(code) || k+f.params > 64 {
		return
	}
	slots := make([]int32, f.params)
	for i := 0; i < f.params; i++ {
		in := &code[k+i]
		// The Store must kill the parameter's register: the skipped
		// prologue never writes it.
		if in.op != bytecode.OpStore || int(in.b) != i || in.nkill != 1 || f.kills[in.kill] != uint32(i) {
			return
		}
		slots[i] = loc[in.a]
	}
	// A later instruction that jumps back into the prologue would see it
	// skipped; the analysis keeps every Local first, but a jump target
	// inside the Stores is refused here.
	for pc := range code {
		in := &code[pc]
		switch in.op {
		case bytecode.OpBranch:
			if int(in.b) < k+f.params || int(in.c) < k+f.params {
				return
			}
		case bytecode.OpJump:
			if int(in.a) < k+f.params {
				return
			}
		}
	}
	t.proN, t.argSlot = int32(k+f.params), slots
}

// intFuse builds t.fast: runs of f's instructions combined into one
// operation each, which charges their steps together. A combined run reads
// its operands where the Loads and Consts it absorbs would have put them
// and does not write those registers, nor the register a fused Branch
// reads: each is killed by the instruction that reads it, and the
// analysis rejects a read of a killed register, so no instruction reads
// them afterwards. An instruction that a jump reaches in the middle of a
// run keeps its own operation in fast, so jumping there runs the rest of
// the run one by one, as the plain loop would.
func intFuse(f *vmFunction, t *intFn, fns []*intFn) {
	code := f.code
	loc := make(map[uint32]int32)
	for pc := 0; pc < len(code) && code[pc].op == bytecode.OpLocal; pc++ {
		loc[code[pc].a] = int32(f.nvals) + int32(code[pc].b)
	}
	// call makes op (at start) the fused call of the Call at pc, whose
	// arguments are the Pushes before it, or reports false.
	call := func(op *intOp, start, pc int) bool {
		in := &code[pc]
		c := int(in.c)
		if c == 0 || c > 64 || pc-c < 0 {
			return false
		}
		for i := pc - c; i < pc; i++ {
			if code[i].op != bytecode.OpPush {
				return false
			}
		}
		g := fns[in.b]
		n := pc - start + 1
		if g.argSlot != nil {
			n += int(g.proN)
			op.flags |= fSkip
		}
		if n > 255 {
			return false
		}
		op.n = uint8(n)
		op.d, op.e = int32(len(t.tab)), int32(c)
		for i := pc - c; i < pc; i++ {
			t.tab = append(t.tab, int32(code[i].a))
		}
		op.g, op.h, op.m = int32(in.b), int32(in.a), int32(pc)
		return true
	}
	t.fast = append([]intOp(nil), t.code...)
	killed := func(in *vmInstr, r uint32) bool {
		for _, k := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
			if k == r {
				return true
			}
		}
		return false
	}
	free := func(pc int) bool { return t.fast[pc].n == 1 }
	// The prologue: Locals, then Stores into variables.
	k := 0
	for k < len(code) && code[k].op == bytecode.OpLocal {
		k++
	}
	m := 0
	for k+m < len(code) && code[k+m].op == bytecode.OpStore {
		m++
	}
	if k+m >= 2 && k+m <= 255 {
		d := int32(len(t.tab))
		for i := k; i < k+m; i++ {
			t.tab = append(t.tab, loc[code[i].a], int32(code[i].b))
		}
		t.fast[0] = intOp{code: iFPro, n: uint8(k + m), c: int32(m), d: d}
	}
	for pc := range code {
		in := &code[pc]
		switch in.op {
		case bytecode.OpBinary:
			if in.b == in.c {
				continue
			}
			op := intOp{code: iFBin, bop: t.code[pc].bop, a: int32(in.a), b: int32(in.b), c: int32(in.c)}
			start := pc
			for range 2 {
				prev := start - 1
				if prev < 0 || !free(prev) {
					break
				}
				src := &code[prev]
				if src.nkill != 0 || src.op != bytecode.OpLoad && src.op != bytecode.OpConst {
					break
				}
				var x bool
				switch {
				case src.a == in.b && op.b == int32(in.b) && op.flags&fXK == 0:
					x = true
				case src.a == in.c && op.c == int32(in.c) && op.flags&fYK == 0:
				default:
					prev = -1
				}
				if prev < 0 || !killed(in, src.a) {
					break
				}
				if src.op == bytecode.OpConst {
					if op.flags&(fXK|fYK) != 0 {
						break
					}
					op.k = t.code[prev].k
					if x {
						op.flags |= fXK
					} else {
						op.flags |= fYK
					}
				} else if x {
					op.b = loc[src.b]
				} else {
					op.c = loc[src.b]
				}
				start = prev
			}
			end := pc
			if next := pc + 1; next < len(code) {
				nx := &code[next]
				switch {
				case nx.op == bytecode.OpBranch && nx.a == in.a && quickCompareOp(bytecode.BinaryOp(in.aux)) && killed(nx, in.a):
					op.code, op.d, op.e = iFBr, int32(nx.b), int32(nx.c)
					if int(nx.b) <= next {
						op.flags |= fBackT
					}
					if int(nx.c) <= next {
						op.flags |= fBackF
					}
					end = next
				case nx.op == bytecode.OpReturn && nx.a == in.a:
					op.code = iFRet
					end = next
				case nx.op == bytecode.OpPush && free(start):
					// [Load|Const] Binary Push... Call
					cp := next
					for cp < len(code) && code[cp].op == bytecode.OpPush {
						cp++
					}
					if cp < len(code) && code[cp].op == bytecode.OpCall && cp-next == int(code[cp].c) {
						fused := op
						fused.code = iFBinCall
						if call(&fused, start, cp) {
							t.fast[start] = fused
							continue
						}
					}
				}
			}
			if n := end - start + 1; n >= 2 && free(start) {
				op.n = uint8(n)
				t.fast[start] = op
			}
		case bytecode.OpReturn:
			if pc > 0 && free(pc-1) && code[pc-1].op == bytecode.OpLoad && code[pc-1].a == in.a {
				t.fast[pc-1] = intOp{code: iFLRet, n: 2, b: loc[code[pc-1].b]}
			}
		case bytecode.OpCall:
			start := pc - int(in.c)
			if start < 0 || !free(start) {
				continue
			}
			op := intOp{code: iFCall}
			if call(&op, start, pc) {
				t.fast[start] = op
			}
		}
	}
}

// runInt runs the call of t with the integer arguments args and returns its
// result, or false having committed nothing. See the comment of intFn.
func (s *vmState) runInt(t *intFn, args []value) (res int64, ok bool) {
	x := s.x
	fns := s.prog.intFns
	steps, next, limit := s.steps, s.next, s.limit
	calls, maxCalls := x.calls, x.limits.callbacks
	// depth is the depth of the top frame, as push computes it.
	depth := len(x.frames) - 1 + len(s.frames)
	maxDepth := x.limits.depth
	done := s.done
	wide := s.h.width == 64
	// The outer call's push.
	if depth+1 > maxDepth || calls >= maxCalls {
		return 0, false
	}
	calls++
	depth++
	stack := s.intStack
	if int(t.size) > len(stack) {
		if stack == nil && s.mem != nil && int(t.size) <= len(s.mem.ints) {
			// The run's scratch, zeroed when it goes back to the pool.
			stack = s.mem.ints[:]
		} else {
			stack = make([]int64, max(int(t.size), 256))
		}
	}
	for i := range args {
		stack[i] = args[i].integer
	}
	frames := s.intFrames[:0]
	pend := s.intArgs[:0]
	defer func() {
		// Kept for the run's next call: they hold only integers.
		s.intStack, s.intFrames, s.intArgs = stack, frames[:0], pend[:0]
		// What a refused run did is done again by the plain path (and
		// a completed one set s.steps to steps).
		s.intWaste += steps - s.steps
	}()
	cancelled := func() bool {
		if done != nil {
			select {
			case <-done:
				return true
			default:
			}
		}
		return false
	}
	// The poll after the outer Call entered its callee.
	if cancelled() {
		return 0, false
	}
	fn := t
	code, fast := fn.code, fn.fast
	base := int32(0)
	top := t.size
	pc := int32(0)
	var (
		i, j, r int64
		op      *intOp
		g       *intFn
		argv    []int32
	)
	for {
		if uint(pc) >= uint(len(code)) {
			return 0, false
		}
		op = &fast[pc]
		// A fused operation may carry the steps past the point where the
		// loop would check them: the check then runs a few instructions
		// late. Past the limit it refuses either way (the plain path stops
		// at the exact step), and a cancellation seen a few pure
		// instructions late is not observable.
		steps += int64(op.n)
		if steps >= next {
			if steps > limit || cancelled() {
				return 0, false
			}
			next = min(limit+1, steps+vmPollInterval)
		}
		switch op.code {
		case iNop:
		case iCheck:
			if cancelled() {
				return 0, false
			}
		case iConst:
			stack[base+op.a] = op.k
		case iMove:
			stack[base+op.a] = stack[base+op.b]
		case iFPro:
			for q := op.d; q < op.d+2*op.c; q += 2 {
				stack[base+fn.tab[q]] = stack[base+fn.tab[q+1]]
			}
		case iBin, iFBin, iFBr, iFRet, iFBinCall:
			if op.flags&fXK != 0 {
				i = op.k
			} else {
				i = stack[base+op.b]
			}
			if op.flags&fYK != 0 {
				j = op.k
			} else {
				j = stack[base+op.c]
			}
			switch op.bop {
			case ibAdd:
				r = i + j
				if (r > i) != (j > 0) {
					return 0, false
				}
			case ibSub:
				r = i - j
				if (r < i) != (j > 0) {
					return 0, false
				}
			case ibMul:
				var exact bool
				if r, exact = mulExact64(i, j); !exact {
					return 0, false
				}
			case ibMod:
				switch j {
				case 0:
					return 0, false
				case -1:
					r = 0
				default:
					r = i % j
				}
			case ibAnd:
				r = i & j
			case ibOr:
				r = i | j
			case ibXor:
				r = i ^ j
			case ibLess:
				r = b2i(i < j)
			case ibLessEq:
				r = b2i(i <= j)
			case ibEq:
				r = b2i(i == j)
			case ibNe:
				r = b2i(i != j)
			}
			if !wide && op.bop <= ibXor && (r < math.MinInt32 || r > math.MaxInt32) {
				return 0, false
			}
			switch op.code {
			case iFBr:
				target, back := op.e, op.flags&fBackF != 0
				if r != 0 {
					target, back = op.d, op.flags&fBackT != 0
				}
				if back && cancelled() {
					return 0, false
				}
				pc = target
				continue
			case iFRet:
				goto ret
			case iFBinCall:
				stack[base+op.a] = r
				goto call
			}
			stack[base+op.a] = r
		case iUn:
			r = stack[base+op.b]
			switch op.bop {
			case iuNeg:
				// -PHP_INT_MIN of the width is a float.
				if r == math.MinInt64 || !wide && r == math.MinInt32 {
					return 0, false
				}
				r = -r
			case iuNot:
				r = b2i(r == 0)
			case iuBitNot:
				r = ^r
			}
			stack[base+op.a] = r
		case iBranch:
			target := op.c
			if stack[base+op.a] != 0 {
				target = op.b
			}
			if target <= pc && cancelled() {
				return 0, false
			}
			pc = target
			continue
		case iJump:
			if op.a <= pc && cancelled() {
				return 0, false
			}
			pc = op.a
			continue
		case iPush:
			pend = append(pend, stack[base+op.a])
		case iCall:
			if depth+1 > maxDepth || calls >= maxCalls {
				return 0, false
			}
			calls++
			depth++
			g = fns[op.b]
			frames = append(frames, intFrame{fn: fn, pc: pc, base: base, dest: op.a})
			nb := top
			top += g.size
			if int(top) > len(stack) {
				grown := make([]int64, 2*int(top))
				copy(grown, stack)
				stack = grown
			}
			n := len(pend) - int(op.c)
			copy(stack[nb:], pend[n:])
			pend = pend[:n]
			base = nb
			fn, code, fast, pc = g, g.code, g.fast, 0
			if cancelled() {
				return 0, false
			}
			continue
		case iFCall:
			goto call
		case iFLRet:
			r = stack[base+op.b]
			goto ret
		case iRet:
			r = stack[base+op.a]
			goto ret
		}
		pc += int32(op.n)
		continue
	call:
		// The fused call of op: the arguments go straight to the callee's
		// slots (its variables when it skips the prologue).
		if depth+1 > maxDepth || calls >= maxCalls {
			return 0, false
		}
		calls++
		depth++
		g = fns[op.g]
		frames = append(frames, intFrame{fn: fn, pc: op.m, base: base, dest: op.h})
		{
			nb := top
			top += g.size
			if int(top) > len(stack) {
				grown := make([]int64, 2*int(top))
				copy(grown, stack)
				stack = grown
			}
			argv = fn.tab[op.d : op.d+op.e]
			if op.flags&fSkip != 0 {
				for q, a := range argv {
					stack[nb+g.argSlot[q]] = stack[base+a]
				}
				pc = g.proN
			} else {
				for q, a := range argv {
					stack[nb+int32(q)] = stack[base+a]
				}
				pc = 0
			}
			base = nb
		}
		fn, code, fast = g, g.code, g.fast
		if cancelled() {
			return 0, false
		}
		continue
	ret:
		if len(frames) == 0 {
			// The poll after the outer Return left its frame.
			if cancelled() {
				return 0, false
			}
			s.steps, s.next, x.calls = steps, next, calls
			return r, true
		}
		{
			c := frames[len(frames)-1]
			frames = frames[:len(frames)-1]
			top = base
			fn, code, fast, base = c.fn, c.fn.code, c.fn.fast, c.base
			stack[base+c.dest] = r
			depth--
			pc = c.pc + 1
		}
		if cancelled() {
			return 0, false
		}
	}
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
