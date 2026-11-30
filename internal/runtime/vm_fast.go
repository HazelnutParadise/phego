package runtime

import (
	"math"
	"math/bits"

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
//     function's Local instructions give them (fastLocs). No fastOp writes
//     a location register.
//   - no Value register holds an array, object or reference. A sequence
//     skips the writes of its temporaries, which is only right when those
//     registers hold nothing to release; fastOps write scalars only, so
//     what holds on entry holds throughout.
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
)

// Jumps folded into the fastOp before them.
const (
	foldNone uint8 = iota
	foldForward
	foldBack
)

type fastOp struct {
	code uint8
	n    uint8 // instructions of the sequence, a folded Jump included
	fold uint8
	bop  uint8 // the bytecode.BinaryOp, for fCmp and the float path
	// xc and yc say the operand is a constant of the program, not a slot;
	// dl that the destination is a local, which may hold anything.
	xc, yc, dl bool
	x, y, dst  int32
	pc         int32 // the first instruction of the sequence
	at         int32 // the Branch or Jump that may poll
	next, alt  int32 // the fastOps that follow (alt: the Branch not taken), or -1
	npc, apc   int32 // and their pcs
}

type fastLoc struct {
	reg  uint32
	want int32
}

// runFast outcomes.
const (
	fastNone = iota // nothing ran: run the plain instruction at pc
	fastGo          // go on at the returned pc, whose step is not charged
	fastStop        // the run ended
)

// buildFast decodes f.quick into f.fast and marks the entries. It runs
// after quicken has formed the sequences and reads nothing else.
func (f *vmFunction) buildFast() {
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
	used := make(map[uint32]bool)
	local := func(reg uint32) (int32, bool) {
		want, ok := locOf[reg]
		if !ok || want <= 0 || int(want) > f.locals || int(reg) >= f.nlocs {
			return 0, false
		}
		used[reg] = true
		return int32(f.nvals) + want - 1, true
	}
	operand := func(mode uint16, field uint32) (slot int32, isConst, ok bool) {
		switch mode {
		case quickReg:
			return int32(field), false, int(field) < f.nvals
		case quickLocal:
			slot, ok = local(field & 0xffff)
			return slot, false, ok
		}
		return int32(field & 0xffff), true, true
	}
	var ops []fastOp
	at := make([]int32, len(f.code))
	for pc := range f.code {
		q := &f.quick[pc]
		op := fastOp{pc: int32(pc), n: 1, next: -1, alt: -1}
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
				if int(q.a) >= f.nvals {
					continue
				}
				op.dst = int32(q.a)
			case quickLocal:
				if op.dst, ok = local(q.a & 0xffff); !ok {
					continue
				}
				op.dl = true
			default:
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
		case opQuickIncDec:
			slot, ok := local(q.b)
			if !ok {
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
	}
	work := false
	for i := range ops {
		if c := ops[i].code; c != fJump && c != fPoll {
			work = true
		}
	}
	if !work {
		return
	}
	inCode := func(pc int32) bool { return pc >= 0 && int(pc) < len(f.code) }
	for i := range ops {
		op := &ops[i]
		// A Jump right after a sequence that stores runs with it.
		if op.code < fLtBr || op.code == fCmp || op.code == fInc || op.code == fDec {
			if j := op.npc; inCode(j) && at[j] != 0 && ops[at[j]-1].code == fJump && op.n < math.MaxUint8 {
				jump := &ops[at[j]-1]
				op.n++
				op.at, op.npc = jump.at, jump.npc
				op.fold = foldForward
				if op.npc <= op.at {
					op.fold = foldBack
				}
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
	}
	quick := append([]vmInstr(nil), f.quick...)
	// The loop enters the chain where a sequence is followed by another
	// fastOp. A Jump or Checkpoint is reached from the chain only, and a
	// sequence with no fastOp after it stays the quickened instruction it
	// was: entering the chain for one operation costs more than it saves.
	entries := 0
	for i := range ops {
		op := &ops[i]
		if op.code == fJump || op.code == fPoll || op.next < 0 && op.alt < 0 {
			continue
		}
		quick[op.pc] = vmInstr{op: opFast}
		entries++
	}
	if entries == 0 {
		return
	}
	f.quickBase = f.quick
	f.quick, f.fast, f.fastAt = quick, ops, at
	for reg := range used {
		f.fastLocs = append(f.fastLocs, fastLoc{reg: reg, want: locOf[reg]})
	}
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
	win := f.win
	nv := fn.nvals
	if len(win) != nv+fn.locals || len(f.regs) != nv || len(f.locals) != fn.locals ||
		nv > 0 && &win[0] != &f.regs[0] || fn.locals > 0 && &win[nv] != &f.locals[0] {
		return pc, fastNone
	}
	for _, m := range fn.fastLocs {
		if f.locs[m.reg] != m.want {
			return pc, fastNone
		}
	}
	for i := 0; i < nv; i++ {
		if win[i].kind >= valueArray {
			return pc, fastNone
		}
	}
	ops := fn.fast
	consts := s.prog.consts
	wide := s.h.width == 64
	next := s.next
	steps := s.steps - 1
	progress := false
	op := &ops[fn.fastAt[pc]-1]
chain:
	for {
		if steps+int64(op.n) >= next {
			break
		}
		var r int64
		switch op.code {
		case fJump:
			steps++
			progress = true
			if op.npc <= op.at {
				f.pc, s.steps = int(op.at), steps
				if s.poll() {
					return 0, fastStop
				}
			}
			if op.next < 0 {
				s.steps = steps
				return int(op.npc), fastGo
			}
			op = &ops[op.next]
			continue
		case fPoll:
			steps++
			progress = true
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
			if op.next < 0 {
				return int(op.npc), fastGo
			}
			op = &ops[op.next]
			continue
		case fInc, fDec:
			d := &win[op.dst]
			if d.kind != valueInt {
				break chain
			}
			i := d.integer
			if op.code == fInc {
				r = i + 1
				if r < i || !wide && r > math.MaxInt32 {
					break chain
				}
			} else {
				r = i - 1
				if r > i || !wide && r < math.MinInt32 {
					break chain
				}
			}
			d.integer = r
			goto stored
		}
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
				fr, cond, kind, ok := numericBinary(bytecode.BinaryOp(op.bop), x, y)
				if !ok {
					break chain
				}
				if kind == valueBool {
					if op.code == fCmp {
						d := &win[op.dst]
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
				d := &win[op.dst]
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
			switch op.code {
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
				d := &win[op.dst]
				if op.dl && d.kind >= valueArray {
					break chain
				}
				*d = value{kind: valueBool, boolean: cond}
				goto stored
			default:
				break chain
			}
			if !wide && (r < math.MinInt32 || r > math.MaxInt32) {
				break chain
			}
			d := &win[op.dst]
			if d.kind == valueInt {
				d.integer = r
			} else {
				if op.dl && d.kind >= valueArray {
					break chain
				}
				*d = value{kind: valueInt, integer: r}
			}
		}
	stored:
		steps += int64(op.n)
		progress = true
		if op.fold == foldBack {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		if op.next < 0 {
			s.steps = steps
			return int(op.npc), fastGo
		}
		op = &ops[op.next]
		continue
	taken:
		steps += int64(op.n)
		progress = true
		if op.npc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		if op.next < 0 {
			s.steps = steps
			return int(op.npc), fastGo
		}
		op = &ops[op.next]
		continue
	untaken:
		steps += int64(op.n)
		progress = true
		if op.apc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		if op.alt < 0 {
			s.steps = steps
			return int(op.apc), fastGo
		}
		op = &ops[op.alt]
	}
	if !progress {
		return pc, fastNone
	}
	s.steps = steps
	return int(op.pc), fastGo
}
