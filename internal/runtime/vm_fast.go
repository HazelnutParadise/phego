package runtime

import (
	"math"
	"math/bits"
	"slices"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// The fast chain (W-17 stage 9B; REQ-001, REQ-025, REQ-026).
//
// A quickened sequence (vm_quick.go) still pays the instruction loop's
// per-dispatch work, a call, and the decoding of its operand modes on every
// run. quicken therefore also decodes the quickened sequences of a function,
// with its Jumps and Checkpoints, into fastOps that name their operands as
// slots of the frame's window and their successors as other fastOps. The
// loop enters the chain at any of them (opFast) and runFast runs fastOp
// after fastOp without going back to the loop.
//
// Every fastOp is one quickened sequence, a Jump or a Checkpoint, and keeps
// that instruction's contract: it first checks that the sequence takes its
// plain path (numeric operands, no overflow, a destination holding nothing
// to release, no step check inside it) and otherwise leaves the chain
// having changed nothing, at its own pc, where the loop runs the format's
// instructions one by one. Steps are charged per sequence as before, and
// cancellation is polled at the same instructions with the same pc and step
// count: every Checkpoint and every backward Jump or Branch.
//
// What a quickened sequence checked on each run and the chain checks once
// on entry:
//   - the location registers the sequences read name the locals the
//     function's Local instructions give them (fastCheck.locs). No fastOp writes
//     a location register.
//   - none of the Value registers the chain's sequences write or leave
//     unwritten (fastCheck.regs: their temporaries, register destinations and
//     IncDec results) holds an array, object or reference. A sequence
//     skips the writes of its temporaries, which is only right when those
//     registers hold nothing to release; fastOps write scalars only, so
//     what holds on entry holds throughout. Two operations write beyond
//     that: fIterNext moves the position kept in the payload of the
//     iterator register, which holds an array, is not in fastCheck.regs and has
//     its kind checked on every run, as iterNext does; and fArraySet
//     writes a scalar into an element of an array only a variable owns.
const opFast bytecode.Opcode = 0xff03

// fastOp codes.
const (
	fAdd uint8 = iota + 1
	fSub
	fMul
	fMod
	fAnd
	fOr
	fXor
	fLtBr
	fLeBr
	fEqBr
	fNeBr
	fIdBr
	fNiBr
	fCmp // a comparison stored as a bool
	fInc
	fDec
	fJump
	fPoll
	fExit // leave the chain for the loop at npc
	// fJumpPoll is a backward Jump to a Checkpoint: both instructions,
	// each with its own step and poll. alt is what follows the Checkpoint.
	fJumpPoll
	// With an integer constant as the right operand, in k.
	fAddI
	fSubI
	fMulI
	fModI
	fLtBrI
	fLeBrI
	fEqBrI
	fNeBrI
	// fElemGet is opQuickElemGet, or [Load array] ArrayGet with the key in
	// a register: x is the window slot of the array variable, y that of the
	// key (variable or register), dst the destination register.
	fElemGet
	// fArraySet is an ArraySet with no result register that writes a
	// scalar: x is the container variable's slot, y the key's slot
	// (register or variable), dst the value's slot; dl says the value is a
	// variable, which must be defined.
	fArraySet
	// fStore is a Store of register x into the variable at slot dst that
	// receives no parameter and kills at most its source register.
	fStore
	// fIterNext and fIterKey are IterNext and IterKey of a foreach over an
	// array by value: x is the iterator register, dst the slot the element
	// or key goes to (a variable with IterLocation, a register otherwise).
	fIterNext
	fIterKey
	// fCall is [Load]... [Push]... Call of a leaf function (vm_leaf.go): k
	// indexes the program's fastCalls, dst is the Call's destination
	// register and n counts the caller's and the callee's instructions.
	fCall
	// fPropGet is [Load object] PropGet by a constant name: x is the
	// object variable's slot, dst the destination register, k the
	// PropGet's inline cache.
	fPropGet
)

type fastOp struct {
	// code is what runFast dispatches on; gen is the operation without
	// the specialization for a constant operand, which the general path
	// dispatches on when the specialized check fails.
	code, gen uint8
	n         uint8 // instructions of the sequence, a folded Jump included
	bop       uint8 // the bytecode.BinaryOp, for fCmp and the float path
	// xc and yc say the operand is a constant of the program, not a slot;
	// dl that the destination is a local, which may hold anything.
	xc, yc, dl bool
	x, y, dst  int32
	pc         int32 // the first instruction of the sequence
	at         int32 // the Branch or Jump that may poll
	next, alt  int32 // the fastOps that follow (alt: the Branch not taken)
	npc, apc   int32 // and their pcs
	k          int64 // the integer constant of a specialized operation
}

type fastLoc struct {
	reg  uint32
	want int32
}

// fastCheck is what an entry to one cycle of the chain checks.
type fastCheck struct {
	locs []fastLoc
	regs []uint32
}

// fastDeclined, when set by a test, is called each time an entry to the
// chain fails its checks. Tests set it from sequential tests only.
var fastDeclined func()

// leafDeclined, when set by a test, is called each time an fCall takes the
// plain path, and leafTurnedOff each time a run turns an fCall off. Tests
// set them from sequential tests only.
var leafDeclined, leafTurnedOff func()

// fastDecline reports a failed entry check at pc.
func (s *vmState) fastDecline(fn *vmFunction, pc int) (int, int) {
	if fastDeclined != nil {
		fastDeclined()
	}
	s.fastRefused(fn, pc)
	return pc, fastNone
}

// fastMinRun is the fewest steps an entry has to run in the chain before
// it leaves on an operand check for the entry to count as worth making.
const fastMinRun = 8

// fastRefused records that the entry at pc left the chain on a check
// after fewer than fastMinRun steps. A loop whose every round does that,
// such as a foreach over objects or a loop reading an array property,
// pays the entry and the check on every round on top of the plain path.
// A run turns the cycle off when leafStreak such entries come each within
// leafGap steps of the previous one, as leafRefused turns an fCall off;
// from then on its entries run the quickened instruction, as an
// unchained loop does. The state belongs to the run's vmState.
func (s *vmState) fastRefused(fn *vmFunction, pc int) {
	if s.fastMiss == nil {
		s.fastMiss = make([]leafMiss, s.prog.fastCycles)
	}
	m := &s.fastMiss[int(fn.fastBase)+int(fn.quick[pc].b)]
	if m.streak > 0 && s.steps-m.last <= leafGap {
		m.streak++
	} else {
		m.streak = 1
	}
	m.last = s.steps
	if m.streak >= leafStreak && !m.off {
		m.off = true
		// A copy made before this cycle went off still chains it.
		if s.fastCode != nil {
			s.fastCode[fn.index] = nil
		}
		if fastTurnedOff != nil {
			fastTurnedOff()
		}
	}
}

// fastOffCode is fn's code for this run with the entries of every cycle
// the run turned off replaced by the quickened instruction, as the
// unchained code has them: a loop of such a cycle then runs as it would
// without the chain, with no entry to it on any round. The copy is the
// run's own.
func (s *vmState) fastOffCode(fn *vmFunction) []vmInstr {
	if s.fastCode == nil {
		s.fastCode = make([][]vmInstr, len(s.prog.funcs))
	}
	if c := s.fastCode[fn.index]; c != nil {
		return c
	}
	c := make([]vmInstr, len(fn.quick))
	copy(c, fn.quick)
	for pc := range c {
		if c[pc].op == opFast && s.fastMiss[int(fn.fastBase)+int(c[pc].b)].off {
			c[pc] = fn.quickBase[pc]
		}
	}
	s.fastCode[fn.index] = c
	return c
}

// codeOf is the code the loop runs for frame f: the function's code, or
// the run's copy of it with the cycles the run turned off unchained.
func (s *vmState) codeOf(f *vmFrame) []vmInstr {
	if s.fastCode != nil {
		if c := s.fastCode[f.fn.index]; c != nil {
			return c
		}
	}
	return f.fn.quick
}

// fastTurnedOff, when set by a test, is called each time a run turns a
// cycle off.
var fastTurnedOff func()

// runFast outcomes.
const (
	fastNone  = iota // nothing ran: run the quickened instruction at pc
	fastGo           // go on at the returned pc, whose step is not charged
	fastStop         // the run ended
	fastPlain        // nothing ran and an operand check failed: run the plain instruction at pc
	fastGuard        // as fastGo, and the operation at that pc failed an operand check
)

// buildFast decodes f.quick into f.fast and marks the entries. It runs
// after quicken has formed the sequences and reads nothing else.
func (f *vmFunction) buildFast(consts []value, leaves []*vmLeaf, closureSteps map[int]int, methodSteps map[string]int, calls *[]fastCall) {
	if len(f.quick) == 0 || &f.quick[0] == &f.code[0] {
		return // nothing was quickened
	}
	if f.nvals+f.locals > math.MaxInt32/2 || len(f.code) > math.MaxInt32/2 {
		return
	}
	// The local each location register names, when every Local instruction
	// that writes it agrees.
	locOf := make(map[uint32]int32)
	for pc := range f.code {
		if in := &f.code[pc]; in.op == bytecode.OpLocal {
			want := int32(in.b) + 1
			if old, ok := locOf[in.a]; ok && old != want {
				want = -1
			}
			locOf[in.a] = want
		}
	}
	// What each accepted operation relies on: the location registers it
	// reads through (locsOf), and the Value registers it writes or leaves
	// unwritten (regsOf: a sequence's temporaries and register
	// destination, an IncDec's result). opLocs and opRegs collect them for
	// the operation being decoded.
	var locsOf, regsOf [][]uint32
	var opLocs, opRegs []uint32
	local := func(reg uint32) (int32, bool) {
		want, ok := locOf[reg]
		if !ok || want <= 0 || int(want) > f.locals || int(reg) >= f.nlocs {
			return 0, false
		}
		opLocs = append(opLocs, reg)
		return int32(f.nvals) + want - 1, true
	}
	temp := func(reg uint32) bool {
		opRegs = append(opRegs, reg)
		return int(reg) < f.nvals
	}
	operand := func(mode uint16, field uint32) (slot int32, isConst, ok bool) {
		switch mode {
		case quickReg:
			return int32(field), false, int(field) < f.nvals
		case quickLocal:
			slot, ok = local(field & 0xffff)
			return slot, false, ok && temp(field>>16)
		}
		return int32(field & 0xffff), true, temp(field >> 16)
	}
	ofClosure := closureStepsOf(f, leaves, closureSteps)
	stepsFor := func(init *vmInstr, k int) (int, bool) {
		if init.aux == bytecode.InitCallable {
			return ofClosure(k)
		}
		if int(init.b) >= len(consts) || consts[init.b].kind != valueString {
			return 0, false
		}
		n, ok := methodSteps[methodStepsKey(consts[init.b].text, k)]
		return n, ok
	}
	var ops []fastOp
	at := make([]int32, len(f.code))
	for pc := range f.code {
		q := &f.quick[pc]
		op := fastOp{pc: int32(pc), n: 1, next: -1, alt: -1}
		opLocs, opRegs = opLocs[:0], opRegs[:0]
		switch q.op {
		case opQuickBinary:
			modes := q.nkill
			op.n = uint8(modes >> 8)
			op.bop = uint8(q.aux)
			var ok bool
			if op.x, op.xc, ok = operand(modes&3, q.b); !ok {
				continue
			}
			if op.y, op.yc, ok = operand(modes>>2&3, q.c); !ok {
				continue
			}
			compare := quickCompareOp(bytecode.BinaryOp(q.aux))
			switch modes >> 4 & 3 {
			case quickReg:
				if !temp(q.a) {
					continue
				}
				op.dst = int32(q.a)
			case quickLocal:
				if op.dst, ok = local(q.a & 0xffff); !ok || !temp(q.a>>16) {
					continue
				}
				op.dl = true
			default:
				if !temp(q.a >> 16) {
					continue
				}
				op.at = int32(pc) + int32(op.n) - 1
				op.npc, op.apc = int32(q.kill), int32(q.cache)
			}
			branch := modes>>4&3 == quickBranch
			switch bytecode.BinaryOp(q.aux) {
			case bytecode.Add:
				op.code = fAdd
			case bytecode.Subtract:
				op.code = fSub
			case bytecode.Multiply:
				op.code = fMul
			case bytecode.Modulo:
				op.code = fMod
			case bytecode.BitAnd:
				op.code = fAnd
			case bytecode.BitOr:
				op.code = fOr
			case bytecode.BitXor:
				op.code = fXor
			case bytecode.Less:
				op.code = fLtBr
			case bytecode.LessOrEqual:
				op.code = fLeBr
			case bytecode.Equal:
				op.code = fEqBr
			case bytecode.NotEqual:
				op.code = fNeBr
			case bytecode.Identical:
				op.code = fIdBr
			case bytecode.NotIdentical:
				op.code = fNiBr
			default:
				continue
			}
			if compare != branch {
				if !compare {
					continue // quicken forms no arithmetic Branch
				}
				op.code = fCmp
			}
			if !branch {
				op.npc = int32(pc) + int32(op.n)
			}
		case opQuickElemGet:
			var ok bool
			if op.x, ok = local(q.b & 0xffff); !ok {
				continue
			}
			if op.y, ok = local(q.c & 0xffff); !ok || !temp(q.b>>16) || !temp(q.c>>16) || !temp(q.a) {
				continue
			}
			op.code, op.n, op.dst, op.npc = fElemGet, 3, int32(q.a), int32(pc)+3
		case bytecode.OpIterNext, bytecode.OpIterKey:
			// IterNext: a iterator, b target; IterKey: b iterator, a target.
			it, dst := q.a, q.b
			if q.op == bytecode.OpIterKey {
				it, dst = q.b, q.a
			}
			flags := bytecode.IterFlags(q.aux)
			if q.nkill != 0 || flags&^bytecode.IterLocation != 0 || int(it) >= f.nvals {
				continue
			}
			var ok bool
			if flags == bytecode.IterLocation {
				op.dst, ok = local(dst)
			} else {
				op.dst, ok = int32(dst), temp(dst)
			}
			if !ok {
				continue
			}
			op.code, op.x, op.npc = fIterNext, int32(it), int32(pc)+1
			if q.op == bytecode.OpIterKey {
				op.code = fIterKey
			}
		case bytecode.OpStore:
			if q.c != 0 || int(q.b) >= f.nvals || q.nkill > 1 || q.nkill == 1 && f.kills[q.kill] != q.b {
				continue
			}
			var ok bool
			if op.dst, ok = local(q.a); !ok {
				continue
			}
			op.code, op.x, op.npc = fStore, int32(q.b), int32(pc)+1
		case bytecode.OpLoad:
			if pc+1 < len(f.code) && f.code[pc+1].op == bytecode.OpInitMethod {
				if !f.closureCall(pc, stepsFor, calls, &op, local, temp) {
					continue
				}
				break
			}
			// [Load object] PropGet by a constant name, as in $c->n,
			// killing only the Load's register: fPropGet through the
			// PropGet's inline cache.
			if pc+1 < len(f.code) && f.code[pc+1].op == bytecode.OpPropGet {
				get := &f.code[pc+1]
				if q.aux != 0 || q.nkill != 0 || f.quick[pc+1].op != bytecode.OpPropGet || get.aux != 0 || get.cache == 0 ||
					get.b != q.a || get.a == q.a || get.nkill != 1 || f.kills[get.kill] != q.a {
					continue
				}
				var ok bool
				if op.x, ok = local(q.b); !ok || !temp(q.a) || !temp(get.a) {
					continue
				}
				op.code, op.n, op.dst, op.k, op.npc = fPropGet, 2, int32(get.a), int64(get.cache), int32(pc)+2
				break
			}
			// [Load array] ArrayGet whose key is in a register, as in
			// $keys[$i % 8]: fElemGet with the key read from that register.
			// The ArrayGet kills the Load's register and may kill the key
			// register; both hold scalars when it runs.
			if pc+1 >= len(f.code) || q.aux != 0 || q.nkill != 0 {
				continue
			}
			get := &f.code[pc+1]
			if f.quick[pc+1].op != bytecode.OpArrayGet || get.aux != 0 || get.b != q.a || get.c == q.a ||
				get.a == q.a || int(get.c) >= f.nvals {
				continue
			}
			ok := true
			for _, k := range f.kills[get.kill : get.kill+uint32(get.nkill)] {
				ok = ok && (k == q.a || k == get.c)
			}
			if !ok || !killedBy(f, get, q.a) {
				continue
			}
			if op.x, ok = local(q.b); !ok || !temp(q.a) || !temp(get.a) {
				continue
			}
			op.code, op.n, op.y, op.dst, op.npc = fElemGet, 2, int32(get.c), int32(get.a), int32(pc)+2
		case opQuickArgs:
			// [Load]... [Push]... Call of a leaf with as many arguments as
			// it has parameters. The Loads' registers, which the Pushes
			// send and kill, are left unwritten, as quickArgs leaves them.
			k := int(q.a)
			if pc+2*k >= len(f.code) {
				continue
			}
			call := &f.code[pc+2*k]
			if call.op != bytecode.OpCall || call.aux != 0 || call.nkill != 0 || int(call.b) >= len(leaves) {
				continue
			}
			lf := leaves[call.b]
			if lf == nil || lf.closure || lf.method || int(call.c) != k || k != lf.params || 2*k+1+lf.steps > math.MaxUint8 || !temp(call.a) {
				continue
			}
			args := make([]int32, k)
			ok := true
			for i := 0; i < k && ok; i++ {
				load := &f.code[pc+i]
				args[i], ok = local(load.b)
				ok = ok && temp(load.a)
			}
			if !ok {
				continue
			}
			*calls = append(*calls, fastCall{leaf: lf, args: args})
			op.code, op.n, op.dst, op.k, op.npc = fCall, uint8(2*k+1+lf.steps), int32(call.a), int64(len(*calls)-1), int32(pc+2*k+1)
		case bytecode.OpArraySet:
			flags := bytecode.ArrayWriteFlags(q.aux)
			if _, result := bytecode.ArraySetResult(q.aux); result {
				continue
			}
			var ok bool
			if op.x, ok = local(q.a); !ok {
				continue
			}
			if flags&bytecode.KeyLocation != 0 {
				op.y, ok = local(q.b)
			} else {
				op.y, ok = int32(q.b), int(q.b) < f.nvals
			}
			if !ok {
				continue
			}
			if flags&bytecode.ValueLocation != 0 {
				op.dst, ok = local(q.c)
				op.dl = true
			} else {
				op.dst, ok = int32(q.c), int(q.c) < f.nvals
			}
			if !ok {
				continue
			}
			// Its kill list may only name the key and value registers:
			// both hold scalars when it runs, and killing a scalar does
			// nothing.
			for _, k := range f.kills[q.kill : q.kill+uint32(q.nkill)] {
				if (flags&bytecode.KeyLocation != 0 || k != q.b) && (flags&bytecode.ValueLocation != 0 || k != q.c) {
					ok = false
				}
			}
			if !ok {
				continue
			}
			op.code, op.npc = fArraySet, int32(pc)+1
		case opQuickIncDec:
			slot, ok := local(q.b)
			if !ok || !temp(q.a) {
				continue
			}
			op.x, op.dst, op.dl = slot, slot, true
			op.code = fDec
			if aux := bytecode.IncDecOp(q.aux); aux == bytecode.PreInc || aux == bytecode.PostInc {
				op.code = fInc
			}
			op.npc = int32(pc) + 1
		case bytecode.OpJump:
			if q.nkill != 0 {
				continue
			}
			op.code, op.at, op.npc = fJump, int32(pc), int32(q.a)
		case bytecode.OpCheckpoint:
			if q.nkill != 0 {
				continue
			}
			op.code, op.at, op.npc = fPoll, int32(pc), int32(pc)+1
		default:
			continue
		}
		ops = append(ops, op)
		at[pc] = int32(len(ops))
		locsOf = append(locsOf, append([]uint32(nil), opLocs...))
		regsOf = append(regsOf, append([]uint32(nil), opRegs...))
	}
	inCode := func(pc int32) bool { return pc >= 0 && int(pc) < len(f.code) }
	for i := range ops {
		op := &ops[i]
		// A forward Jump right after a sequence that stores runs with it;
		// a backward Jump polls and stays an operation of its own.
		if op.code < fLtBr || op.code == fCmp || op.code == fInc || op.code == fDec {
			if j := op.npc; inCode(j) && at[j] != 0 && ops[at[j]-1].code == fJump && ops[at[j]-1].npc > j && op.n < math.MaxUint8 {
				op.n++
				op.npc = ops[at[j]-1].npc
			}
		}
	}
	for i := range ops {
		op := &ops[i]
		if inCode(op.npc) && at[op.npc] != 0 {
			op.next = at[op.npc] - 1
		}
		if op.code >= fLtBr && op.code <= fNiBr && inCode(op.apc) && at[op.apc] != 0 {
			op.alt = at[op.apc] - 1
		}
		specializeFast(op, consts)
	}
	quick := append([]vmInstr(nil), f.quick...)
	// The loop enters the chain where a sequence is followed by another
	// fastOp. A Jump or Checkpoint is reached from the chain only, and a
	// sequence with no fastOp after it stays the quickened instruction it
	// was: entering the chain for one operation costs more than it saves.
	// Only where the chain can go round a loop without leaving: at an
	// operation that lies on a cycle of the chain. Entering costs a few
	// checks. Straight-line code runs each sequence once per call (the
	// recursion workload lost 4% to 14%), and a loop that leaves the
	// chain on every round, for a Yield or a Call, pays the entry every
	// round (the generator workload lost 4% on one amd64 CPU).
	comp := fastComponents(ops)
	// A loop with a foreach is entered at its IterNext only: when the
	// iterator is not an array the chain declines there at once, and the
	// loop's body runs as quickened instructions, as without the chain.
	iterLoop := make(map[int32]bool)
	for i := range ops {
		if ops[i].code == fIterNext && comp[i] >= 0 {
			iterLoop[comp[i]] = true
		}
	}
	entries := 0
	for i := range ops {
		op := &ops[i]
		if op.gen == fJump || op.gen == fPoll || op.next < 0 && op.alt < 0 || comp[i] < 0 ||
			iterLoop[comp[i]] && op.code != fIterNext {
			continue
		}
		entry := vmInstr{op: opFast, b: uint32(comp[i])}
		if op.code == fIterNext {
			// The loop checks the iterator itself before it calls
			// runFast (see the opFast case of vmState.loop).
			entry.a = uint32(op.x) + 1
		}
		if op.code == fCall {
			// The chain leaves an fCall it does not take (vm_leaf.go) on
			// an operand check, and the loop would then run the plain
			// Loads and Call at the entry. c tells it to run the quickened
			// call instead, as it did before batch four: no check of that
			// call is the one the fCall failed.
			entry.c = 1
		}
		quick[op.pc] = entry
		entries++
	}
	if entries == 0 {
		return
	}
	for i := range ops {
		op := &ops[i]
		if op.gen == fJump && op.npc <= op.at && op.next >= 0 && ops[op.next].gen == fPoll {
			op.code, op.alt, op.apc = fJumpPoll, ops[op.next].next, ops[op.next].npc
		}
	}
	// Every successor outside the chain becomes an fExit, so that an
	// operation always has a next one.
	exit := func(pc int32) int32 {
		ops = append(ops, fastOp{code: fExit, gen: fExit, pc: pc, npc: pc})
		return int32(len(ops) - 1)
	}
	for i, n := 0, len(ops); i < n; i++ {
		if ops[i].next < 0 {
			ops[i].next = exit(ops[i].npc)
		}
		if g := ops[i].gen; (g >= fLtBr && g <= fNiBr || ops[i].code == fJumpPoll) && ops[i].alt < 0 {
			ops[i].alt = exit(ops[i].apc)
		}
	}
	f.quickBase = f.quick
	f.quick, f.fast, f.fastAt = quick, ops, at
	f.fastChecks = fastEntryChecks(ops, comp, locsOf, regsOf, locOf)
}

// fastEntryChecks gives each cycle of the chain what an entry to it checks:
// the location registers and Value registers of every operation the chain
// can reach from the cycle, through next and alt, before it exits. A
// register the function uses elsewhere, such as one that held a temporary
// while an array was built before a foreach, may hold anything inside this
// loop and is not checked. Index c is the cycle numbered c by
// fastComponents; cycles with no entry get an empty check.
//
// An fExit has no successors here: runFast returns at it. The reachable
// sets are built once per strongly connected component, in the order
// Tarjan completes them (every component a component reaches completes
// before it), as bitsets over the registers the chain uses, so the work is
// linear in the operations times the words of a set, not one search per
// cycle.
func fastEntryChecks(ops []fastOp, comp []int32, locsOf, regsOf [][]uint32, locOf map[uint32]int32) []fastCheck {
	n := int32(-1)
	for _, c := range comp {
		n = max(n, c)
	}
	checks := make([]fastCheck, n+1)
	if n < 0 {
		return checks
	}
	// Dense bit numbers: location registers first, then Value registers.
	bit := make(map[[2]uint32]int)
	var names [][2]uint32 // {0 or 1, register}
	number := func(kind, r uint32) {
		if _, ok := bit[[2]uint32{kind, r}]; !ok {
			bit[[2]uint32{kind, r}] = len(names)
			names = append(names, [2]uint32{kind, r})
		}
	}
	for j := range locsOf {
		for _, r := range locsOf[j] {
			number(0, r)
		}
		for _, r := range regsOf[j] {
			number(1, r)
		}
	}
	words := (len(names) + 63) / 64
	succ := func(i int32) [2]int32 {
		if ops[i].gen == fExit {
			return [2]int32{-1, -1}
		}
		return [2]int32{ops[i].next, ops[i].alt}
	}
	sccOf := make([]int32, len(ops)) // the component's index in sets
	var sets [][]uint64              // per component, in completion order
	fastTarjan(len(ops), succ, func(members []int32) {
		c := int32(len(sets))
		set := make([]uint64, words)
		for _, j := range members {
			sccOf[j] = c
		}
		for _, j := range members {
			if int(j) < len(locsOf) {
				for _, r := range locsOf[j] {
					k := bit[[2]uint32{0, r}]
					set[k/64] |= 1 << (k % 64)
				}
				for _, r := range regsOf[j] {
					k := bit[[2]uint32{1, r}]
					set[k/64] |= 1 << (k % 64)
				}
			}
			for _, w := range succ(j) {
				if w >= 0 && sccOf[w] != c {
					for x, v := range sets[sccOf[w]] {
						set[x] |= v
					}
				}
			}
		}
		sets = append(sets, set)
	})
	done := make([]bool, n+1)
	for i, c := range comp {
		if c < 0 || done[c] {
			continue
		}
		done[c] = true
		ck := &checks[c]
		for k, name := range names { // names are in first-use order; sorted below
			if sets[sccOf[i]][k/64]&(1<<(k%64)) == 0 {
				continue
			}
			if name[0] == 0 {
				ck.locs = append(ck.locs, fastLoc{reg: name[1], want: locOf[name[1]]})
			} else {
				ck.regs = append(ck.regs, name[1])
			}
		}
		slices.SortFunc(ck.locs, func(a, b fastLoc) int { return int(a.reg) - int(b.reg) })
		slices.Sort(ck.regs)
	}
	return checks
}

// specializeFast sets op.gen and gives a sequence whose right operand is an
// integer constant its specialized code.
func specializeFast(op *fastOp, consts []value) {
	op.gen = op.code
	if !op.xc && op.yc && int(op.y) < len(consts) && consts[op.y].kind == valueInt {
		k := consts[op.y].integer
		c := uint8(0)
		switch op.code {
		case fAdd:
			c = fAddI
		case fSub:
			c = fSubI
		case fMul:
			c = fMulI
		case fMod:
			if k != 0 && k != -1 {
				c = fModI
			}
		case fLtBr:
			c = fLtBrI
		case fLeBr:
			c = fLeBrI
		case fEqBr, fIdBr:
			c = fEqBrI
		case fNeBr, fNiBr:
			c = fNeBrI
		}
		if c != 0 {
			op.code, op.k = c, k
		}
	}
}

// fastCycles reports, for each operation, whether it lies on a cycle of the
// chain: whether following next and alt from it can come back to it. It is
// Tarjan's strongly connected components without recursion; successors of
// -1 lead out of the chain.
func fastCycles(ops []fastOp) []bool {
	comp := fastComponents(ops)
	cyclic := make([]bool, len(ops))
	for i, c := range comp {
		cyclic[i] = c >= 0
	}
	return cyclic
}

// fastComponents numbers the cycles of the chain: for each operation, the
// root of the strongly connected component it lies on, or -1 when it lies
// on no cycle.
func fastComponents(ops []fastOp) []int32 {
	// alt is -1 for everything but a Branch, whatever its specialized code.
	succ := func(i int32) [2]int32 { return [2]int32{ops[i].next, ops[i].alt} }
	comp := make([]int32, len(ops))
	for i := range comp {
		comp[i] = -1
	}
	fastTarjan(len(ops), succ, func(members []int32) {
		root := members[len(members)-1]
		if len(members) == 1 {
			s := succ(root)
			if s[0] != root && s[1] != root {
				return // no cycle
			}
		}
		for _, w := range members {
			comp[w] = root
		}
	})
	return comp
}

// fastTarjan calls component with the members of each strongly connected
// component of the graph of n nodes, the root last, in the order Tarjan
// completes them: a component is reported after every component it
// reaches. It is iterative, so a long chain cannot overflow the stack.
func fastTarjan(n int, succ func(int32) [2]int32, component func(members []int32)) {
	index := make([]int32, n) // visit order plus one; 0 is unvisited
	low := make([]int32, n)
	onStack := make([]bool, n)
	type frame struct {
		node int32
		edge int8
	}
	var stack []int32
	var work []frame
	next := int32(0)
	for root := 0; root < n; root++ {
		if index[root] != 0 {
			continue
		}
		work = append(work, frame{node: int32(root)})
		for len(work) > 0 {
			fr := &work[len(work)-1]
			v := fr.node
			if fr.edge == 0 && index[v] == 0 {
				next++
				index[v], low[v] = next, next
				stack = append(stack, v)
				onStack[v] = true
			}
			if fr.edge < 2 {
				w := succ(v)[fr.edge]
				fr.edge++
				switch {
				case w < 0 || w == v:
				case index[w] == 0:
					work = append(work, frame{node: w})
				case onStack[w]:
					low[v] = min(low[v], index[w])
				}
				continue
			}
			work = work[:len(work)-1]
			if len(work) > 0 {
				parent := work[len(work)-1].node
				low[parent] = min(low[parent], low[v])
			}
			if low[v] != index[v] {
				continue
			}
			top := len(stack) - 1
			for stack[top] != v {
				top--
			}
			members := stack[top:]
			for _, w := range members {
				onStack[w] = false
			}
			// The root v is stack[top]: report it last.
			members = append(members[1:len(members):len(members)], v)
			component(members)
			stack = stack[:top]
		}
	}
}

// killedBy reports whether instruction in kills register r.
func killedBy(f *vmFunction, in *vmInstr, r uint32) bool {
	for _, k := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
		if k == r {
			return true
		}
	}
	return false
}

// fastElemGet runs fElemGet for fastOther.
func (s *vmState) fastElemGet(win []value, op *fastOp) bool {
	h := s.h
	c, k := &win[op.x], &win[op.y]
	if c.kind != valueArray || c.array == nil || c.array.owner != h || h.closed {
		return false
	}
	key, plain := h.plainKey(k)
	if !plain {
		return false
	}
	arr := c.array
	b, found := arr.lookup(key)
	if !found || b.val.kind >= valueArray {
		return false
	}
	// As quickElemGet: the Load's owner and its kill buffer the
	// array as a possible cycle root.
	if arr != h.rootedArray {
		h.possibleRoot(arr)
		h.rootedArray = arr
	}
	win[op.dst] = b.val
	return true
}

// fastIterNext runs fIterNext for fastOther.
func (s *vmState) fastIterNext(win []value, op *fastOp) bool {
	// iterNext on an array by value when the next position holds
	// an element: the position moves past it and the element's
	// value (through a reference) is stored as iterStore does for
	// a scalar over a scalar. The end of the array, a deleted
	// slot, an object or a reference iterator leaves the chain.
	it := &win[op.x]
	if it.kind != valueArray || it.integer < 0 || it.integer >= int64(len(it.array.buckets)) {
		return false
	}
	b := it.array.buckets[it.integer]
	if b == nil {
		return false
	}
	v, d := b.val, &win[op.dst]
	if v.kind == valueReference {
		v = v.ref.target
	}
	if v.kind >= valueArray || d.kind >= valueArray {
		return false
	}
	it.integer++
	*d = v
	return true
}

// fastIterKey runs fIterKey for fastOther.
func (s *vmState) fastIterKey(win []value, op *fastOp) bool {
	h := s.h
	it := &win[op.x]
	if it.kind != valueArray || it.integer <= 0 || it.integer > int64(len(it.array.buckets)) {
		return false
	}
	b, d := it.array.buckets[it.integer-1], &win[op.dst]
	if b == nil || d.kind >= valueArray {
		return false
	}
	if b.key.isString {
		*d = stringValue(b.key.text)
	} else {
		*d = h.number(b.key.integer)
	}
	return true
}

// fastStore runs fStore for fastOther.
func (s *vmState) fastStore(win []value, op *fastOp) bool {
	// Store's plain path: a scalar over a scalar, which retains and
	// releases nothing. Anything else goes through assignPHP.
	v, d := win[op.x], &win[op.dst]
	if v.kind >= valueArray || d.kind >= valueArray {
		return false
	}
	if v.kind == valueUndefined {
		v = nullValue()
	}
	*d = v
	return true
}

// fastArraySet runs fArraySet for fastOther.
func (s *vmState) fastArraySet(win []value, op *fastOp) bool {
	h := s.h
	c := &win[op.x]
	if c.kind != valueArray {
		return false
	}
	v := win[op.dst]
	if v.kind >= valueArray || op.dl && v.kind == valueUndefined {
		return false
	}
	if v.kind == valueUndefined {
		v = nullValue()
	}
	b, key, found, plain := s.scalarWritePlan(c.array, &win[op.y])
	if !plain {
		return false
	}
	// The checks that can end the run stay with the write. When one
	// fails the chain leaves here, and the ArraySet the loop then
	// runs meets the same state and ends the run as it would have.
	if s.stopped() || h.runtimeCheck() != nil {
		return false
	}
	if !found {
		b = c.array.insert(key, nullValue(), h.width)
	}
	b.val = v
	return true
}

// fastOther runs the chain operations that are not arithmetic, branches or
// polls. They are kept out of runFast in one call: inlined there they made
// its frame three times larger (688 bytes of locals on amd64 against 216 on
// d27ca59, Go 1.26.5), which slowed the integer and float loops (the
// float workload +2% to +6% on the runners, run 47405790736). False leaves the chain at the
// operation having changed nothing.
//
//go:noinline
func (s *vmState) fastOther(win []value, op *fastOp) bool {
	switch op.code {
	case fElemGet:
		return s.fastElemGet(win, op)
	case fIterNext:
		return s.fastIterNext(win, op)
	case fIterKey:
		return s.fastIterKey(win, op)
	case fStore:
		return s.fastStore(win, op)
	case fArraySet:
		return s.fastArraySet(win, op)
	}
	// fCall is tested after the switch, not as one of its cases: a case
	// made the compiler reorder the switch so that fArraySet and fElemGet
	// no longer fall through, which cost array_rw 6% on two amd64 CPUs
	// (W-17 stage 9B batch four).
	if op.code == fCall {
		return s.fastCall(win, op)
	}
	if op.code == fPropGet {
		return s.fastPropGet(win, op)
	}
	return false
}

// fastPropGet runs fPropGet for fastOther: a declared property of the
// object in variable x read into register dst, as Load and a PropGet that
// hits its inline cache do. It reports false, having changed nothing,
// unless both take their plain path: the variable holds an object of this
// run that is not lazy, the cache matches its class and the frame's scope,
// and the property holds a value that is not an array, object or
// reference target of those kinds. The Load takes an owner of the object
// and the PropGet's kill list drops it again, which leaves its count as it
// was and buffers it as a possible cycle root (heap.release); fastPropGet
// buffers it the same way.
func (s *vmState) fastPropGet(win []value, op *fastOp) bool {
	v := win[op.x]
	if v.kind != valueObject || s.caches == nil {
		return false
	}
	o, h := v.object, s.h
	if h.closed || o.lazy != nil || o.props == nil || !h.owned(&v) {
		return false
	}
	c := &s.caches[op.k-1]
	if !c.readable || c.class != o.class || c.scope != s.frames[len(s.frames)-1].scope {
		return false
	}
	p := o.props.declared[c.slot]
	if p.kind == valueUndefined {
		return false
	}
	if p.kind == valueReference {
		p = p.ref.target
	}
	if p.kind >= valueArray {
		return false
	}
	win[op.dst] = p
	if o != h.rootedObject {
		h.possibleRoot(o)
		h.rootedObject = o
	}
	return true
}

// fastCall runs fCall: the leaf call, or false (reported to leafDeclined)
// where the plain call has to make it.
func (s *vmState) fastCall(win []value, op *fastOp) bool {
	// An fCall this run turned off ends the chain where the Call did
	// before batch four, without trying the leaf (vm_leaf.go).
	if m := s.leafMiss; m != nil && m[op.k].off {
		return false
	}
	if s.fastCallLeaf(win, op) {
		return true
	}
	if leafDeclined != nil {
		leafDeclined()
	}
	s.leafRefused(op.k)
	return false
}

// mulExact64 is the product of two 64-bit integers and whether it is exact.
func mulExact64(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	// The signed high word of the 128-bit product.
	h := int64(hi) - (a >> 63 & b) - (b >> 63 & a)
	return int64(lo), h == int64(lo)>>63
}

// numericBinary is op on a float and a float or integer, the operations
// whose result stays in doubles: PHP converts the integer operand to a
// double. It reports false for any other operands or operation.
func numericBinary(op bytecode.BinaryOp, x, y *value) (fr float64, cond bool, kind valueKind, ok bool) {
	var g, k float64
	switch {
	case x.kind == valueFloat:
		g = x.floating
	case x.kind == valueInt:
		g = float64(x.integer)
	default:
		return 0, false, 0, false
	}
	switch {
	case y.kind == valueFloat:
		k = y.floating
	case y.kind == valueInt:
		k = float64(y.integer)
	default:
		return 0, false, 0, false
	}
	if x.kind == valueInt && y.kind == valueInt {
		return 0, false, 0, false
	}
	switch op {
	case bytecode.Add:
		return g + k, false, valueFloat, true
	case bytecode.Subtract:
		return g - k, false, valueFloat, true
	case bytecode.Multiply:
		return g * k, false, valueFloat, true
	case bytecode.Less:
		return 0, g < k, valueBool, true
	case bytecode.LessOrEqual:
		return 0, g <= k, valueBool, true
	case bytecode.Equal:
		return 0, g == k, valueBool, true
	case bytecode.NotEqual:
		return 0, g != k, valueBool, true
	case bytecode.Identical:
		return 0, x.kind == y.kind && g == k, valueBool, true
	case bytecode.NotIdentical:
		return 0, x.kind != y.kind || g != k, valueBool, true
	}
	return 0, false, 0, false
}

// runFast runs the chain from the fastOp at pc, whose step the loop has
// charged. See the outcomes above.
func (s *vmState) runFast(f *vmFrame, pc int) (int, int) {
	fn := f.fn
	nv := fn.nvals
	// The window: regs with locals right behind them in the same block.
	if len(f.regs) != nv || len(f.locals) != fn.locals || cap(f.regs) < nv+fn.locals {
		return pc, fastNone
	}
	win := f.regs[:nv+fn.locals]
	if fn.locals > 0 && &win[nv] != &f.locals[0] {
		return pc, fastNone
	}
	ck := &fn.fastChecks[fn.quick[pc].b]
	for _, m := range ck.locs {
		if f.locs[m.reg] != m.want {
			return s.fastDecline(fn, pc)
		}
	}
	for _, r := range ck.regs {
		if win[r].kind >= valueArray {
			return s.fastDecline(fn, pc)
		}
	}
	ops := fn.fast
	consts := s.prog.consts
	wide := s.h.width == 64
	next := s.next
	start := s.steps - 1
	steps := start
	op := &ops[fn.fastAt[pc]-1]
chain:
	for {
		if steps+int64(op.n) >= next {
			break
		}
		var r int64
		var d *value
		switch op.code {
		case fExit:
			s.steps = steps
			return int(op.npc), fastGo
		case fJump:
			steps++
			if op.npc <= op.at {
				f.pc, s.steps = int(op.at), steps
				if s.poll() {
					return 0, fastStop
				}
			}
			op = &ops[op.next]
			continue
		case fJumpPoll:
			steps++
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
			if steps+1 >= next {
				// The Checkpoint's step check: the loop makes it.
				return int(op.npc), fastGo
			}
			steps++
			f.pc, s.steps = int(op.npc), steps
			if s.poll() {
				return 0, fastStop
			}
			op = &ops[op.alt]
			continue
		case fPoll:
			steps++
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
			op = &ops[op.next]
			continue
		case fElemGet, fIterNext, fIterKey, fStore, fArraySet, fCall, fPropGet:
			if !s.fastOther(win, op) {
				break chain
			}
			steps += int64(op.n)
			op = &ops[op.next]
			continue
		case fInc:
			d = &win[op.dst]
			r = d.integer + 1
			if d.kind != valueInt || r < d.integer || !wide && r > math.MaxInt32 {
				break chain
			}
			d.integer = r
			steps += int64(op.n)
			op = &ops[op.next]
			continue
		case fDec:
			d = &win[op.dst]
			r = d.integer - 1
			if d.kind != valueInt || r > d.integer || !wide && r < math.MinInt32 {
				break chain
			}
			d.integer = r
			steps += int64(op.n)
			op = &ops[op.next]
			continue
		// The sequences whose right operand is an integer constant: its
		// kind and value are known, so only the left operand is checked.
		case fAddI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer + op.k
			if (r > x.integer) != (op.k > 0) {
				break chain
			}
			goto storeInt
		case fSubI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer - op.k
			if (r < x.integer) != (op.k > 0) {
				break chain
			}
			goto storeInt
		case fMulI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			var exact bool
			if r, exact = mulExact64(x.integer, op.k); !exact {
				break chain
			}
			goto storeInt
		case fModI:
			// buildFast leaves a divisor of 0 or -1 to the general path.
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer % op.k
			goto storeInt
		case fLtBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer < op.k {
				goto taken
			}
			goto untaken
		case fLeBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer <= op.k {
				goto taken
			}
			goto untaken
		case fEqBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer == op.k {
				goto taken
			}
			goto untaken
		case fNeBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer != op.k {
				goto taken
			}
			goto untaken
		}
	general:
		{
			var x, y *value
			if op.xc {
				x = &consts[op.x]
			} else {
				x = &win[op.x]
			}
			if op.yc {
				y = &consts[op.y]
			} else {
				y = &win[op.y]
			}
			if x.kind != valueInt || y.kind != valueInt {
				var fr float64
				var cond, ok bool
				var kind valueKind
				if (x.kind == valueFloat || x.kind == valueInt) && (y.kind == valueFloat || y.kind == valueInt) {
					g, k := x.floating, y.floating
					if x.kind == valueInt {
						g = float64(x.integer)
					}
					if y.kind == valueInt {
						k = float64(y.integer)
					}
					ok = true
					switch op.gen {
					case fAdd:
						fr, kind = g+k, valueFloat
					case fSub:
						fr, kind = g-k, valueFloat
					case fMul:
						fr, kind = g*k, valueFloat
					case fLtBr:
						cond, kind = g < k, valueBool
					case fLeBr:
						cond, kind = g <= k, valueBool
					default:
						fr, cond, kind, ok = numericBinary(bytecode.BinaryOp(op.bop), x, y)
					}
				} else {
					fr, cond, kind, ok = numericBinary(bytecode.BinaryOp(op.bop), x, y)
				}
				if !ok {
					break chain
				}
				if kind == valueBool {
					if op.gen == fCmp {
						d = &win[op.dst]
						if op.dl && d.kind >= valueArray {
							break chain
						}
						*d = value{kind: valueBool, boolean: cond}
						goto stored
					}
					if cond {
						goto taken
					}
					goto untaken
				}
				d = &win[op.dst]
				if d.kind == valueFloat {
					d.floating = fr
				} else {
					if op.dl && d.kind >= valueArray {
						break chain
					}
					*d = value{kind: valueFloat, floating: fr}
				}
				goto stored
			}
			i, j := x.integer, y.integer
			switch op.gen {
			case fAdd:
				r = i + j
				if (r > i) != (j > 0) {
					break chain
				}
			case fSub:
				r = i - j
				if (r < i) != (j > 0) {
					break chain
				}
			case fMul:
				var exact bool
				if r, exact = mulExact64(i, j); !exact {
					break chain
				}
			case fMod:
				if j == 0 || j == -1 {
					break chain
				}
				r = i % j
			case fAnd:
				r = i & j
			case fOr:
				r = i | j
			case fXor:
				r = i ^ j
			case fLtBr:
				if i < j {
					goto taken
				}
				goto untaken
			case fLeBr:
				if i <= j {
					goto taken
				}
				goto untaken
			case fEqBr, fIdBr:
				if i == j {
					goto taken
				}
				goto untaken
			case fNeBr, fNiBr:
				if i != j {
					goto taken
				}
				goto untaken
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
				d = &win[op.dst]
				if op.dl && d.kind >= valueArray {
					break chain
				}
				*d = value{kind: valueBool, boolean: cond}
				goto stored
			default:
				break chain
			}
		}
	storeInt:
		if !wide && (r < math.MinInt32 || r > math.MaxInt32) {
			break chain
		}
		d = &win[op.dst]
		if d.kind == valueInt {
			d.integer = r
		} else {
			if op.dl && d.kind >= valueArray {
				break chain
			}
			*d = value{kind: valueInt, integer: r}
		}
	stored:
		steps += int64(op.n)
		op = &ops[op.next]
		continue
	taken:
		steps += int64(op.n)
		if op.npc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		op = &ops[op.next]
		continue
	untaken:
		steps += int64(op.n)
		if op.apc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		op = &ops[op.alt]
		continue
	}
	// The loop ended on a step check (the loop makes it) or on an
	// operation's own check, which the same operation would fail again.
	guard := steps+int64(op.n) < next
	if steps == start {
		if guard {
			return pc, fastPlain
		}
		return pc, fastNone
	}
	s.steps = steps
	if guard && fn.quick[op.pc].op == opFast {
		return int(op.pc), fastGuard
	}
	return int(op.pc), fastGo
}
