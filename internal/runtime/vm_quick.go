package runtime

import (
	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// Quickened instructions (W-17 stage 9). NewProgram keeps every function's
// decoded code as it is and builds a second slice of the same length,
// vmFunction.quick, that the instruction loop dispatches from. It differs
// from the code only at the first instruction of a sequence that can run as
// one dispatch: there it holds an internal opcode describing the whole
// sequence. The sequence's own instructions stay where they are, so a jump
// into the middle of it, a handler, a backtrace and every helper that reads
// the frame's code see the format's instructions.
//
// A quickened instruction first checks that every instruction of its
// sequence would take its plain path: integer operands, no reference, no
// undefined variable, no overflow, no composite value to release, and no
// step check falling inside the sequence. If any check fails it has changed
// nothing, and the loop runs the original first instruction instead; the
// rest of the sequence then follows one by one. When the checks hold it
// does what the sequence does and charges the sequence's steps, so step
// counts, the step limit and the cancellation polls are those of the
// separate instructions.
//
// The temporaries of a sequence (the registers its Load and Const write,
// and a result that the following Store or Branch consumes) are not
// written. That is unobservable only for a register that is dead after the
// sequence, so a sequence is formed only where the liveness analysis put
// the temporary in the kill list of the instruction that last reads it.
// Without liveness there are no kill lists and nothing is quickened.
const (
	// opQuickBinary is [Load|Const] [Load|Const] Binary [Store|Branch] with
	// integer operands, or with a float and a float or integer operand
	// for the arithmetic and comparisons that stay in doubles.
	opQuickBinary bytecode.Opcode = 0xff01
	// opQuickIncDec is IncDec on an integer variable whose result register
	// dies at once ($i++ as a statement).
	opQuickIncDec bytecode.Opcode = 0xff02
)

// Operand and destination modes of opQuickBinary, packed in vmInstr.nkill:
// bits 0-1 the left operand, 2-3 the right operand, 4-5 the destination and
// bits 8-15 the number of instructions of the sequence.
const (
	quickReg   = 0 // a Value register
	quickLocal = 1 // a Location register naming a local variable
	quickConst = 2 // a constant
	// Destinations: quickReg, quickLocal (the Store), or the Branch.
	quickBranch = 2
)

// quickMaxIndex bounds every register and constant index of a quickened
// sequence: two of them share one 32-bit field.
const quickMaxIndex = 1 << 16

// quicken builds f.quick. It reads only f.code and the kill lists.
func (f *vmFunction) quicken() {
	f.quick = f.code
	if !f.liveKnown || len(f.kills) == 0 {
		return
	}
	var quick []vmInstr
	put := func(pc int, in vmInstr) {
		if quick == nil {
			quick = append([]vmInstr(nil), f.code...)
		}
		quick[pc] = in
	}
	killed := func(in *vmInstr, r uint32) bool {
		for _, k := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
			if k == r {
				return true
			}
		}
		return false
	}
	// source reports whether the instruction at pc is a Load or Const that
	// only writes register r, and how the sequence reads its operand.
	source := func(pc int, r uint32) (mode uint16, index uint32, ok bool) {
		if pc < 0 {
			return 0, 0, false
		}
		in := &f.code[pc]
		if in.a != r || in.nkill != 0 || in.b >= quickMaxIndex {
			return 0, 0, false
		}
		switch in.op {
		case bytecode.OpLoad:
			return quickLocal, in.b, true
		case bytecode.OpConst:
			return quickConst, in.b, true
		}
		return 0, 0, false
	}
	for pc := range f.code {
		in := &f.code[pc]
		switch in.op {
		case bytecode.OpIncDec:
			if in.nkill == 1 && f.kills[in.kill] == in.a && in.a < quickMaxIndex && in.b < quickMaxIndex {
				q := *in
				q.op = opQuickIncDec
				put(pc, q)
			}
		case bytecode.OpBinary:
			if !quickBinaryOp(bytecode.BinaryOp(in.aux)) || in.a >= quickMaxIndex || in.b >= quickMaxIndex || in.c >= quickMaxIndex {
				continue
			}
			// The Binary may kill only its own operands.
			own := true
			for _, k := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
				if k != in.b && k != in.c {
					own = false
				}
			}
			if !own || in.b == in.c {
				continue
			}
			start := pc
			q := vmInstr{op: opQuickBinary, aux: in.aux, b: in.b, c: in.c}
			var modes uint16
			// The operands' Load and Const directly before the Binary, in
			// either order: neither reads what the other writes.
			for range 2 {
				if modes>>2&3 == 0 && q.c == in.c && killed(in, in.c) {
					if m, idx, ok := source(start-1, in.c); ok {
						modes |= m << 2
						q.c = idx | in.c<<16
						start--
						continue
					}
				}
				if q.b == in.b && modes&3 == 0 && killed(in, in.b) {
					if m, idx, ok := source(start-1, in.b); ok {
						modes |= m
						q.b = idx | in.b<<16
						start--
					}
				}
			}
			end := pc
			q.a = in.a
			if pc+1 < len(f.code) {
				next := &f.code[pc+1]
				switch {
				case next.op == bytecode.OpStore && next.b == in.a && next.c == 0 && next.a < quickMaxIndex &&
					next.nkill == 1 && f.kills[next.kill] == in.a:
					modes |= quickLocal << 4
					q.a = next.a | in.a<<16
					end++
				case next.op == bytecode.OpBranch && next.a == in.a && quickCompareOp(bytecode.BinaryOp(in.aux)) &&
					next.nkill == 1 && f.kills[next.kill] == in.a:
					modes |= quickBranch << 4
					q.a = in.a << 16
					q.kill, q.cache = next.b, next.c
					end++
				}
			}
			n := end - start + 1
			if n < 2 {
				continue
			}
			q.nkill = modes | uint16(n)<<8
			put(start, q)
		}
	}
	if quick != nil {
		f.quick = quick
	}
}

// quickBinaryOp reports the operations opQuickBinary computes.
func quickBinaryOp(op bytecode.BinaryOp) bool {
	switch op {
	case bytecode.Add, bytecode.Subtract, bytecode.Multiply, bytecode.Modulo,
		bytecode.BitAnd, bytecode.BitOr, bytecode.BitXor:
		return true
	}
	return quickCompareOp(op)
}

// quickCompareOp reports the operations whose result is a bool.
func quickCompareOp(op bytecode.BinaryOp) bool {
	switch op {
	case bytecode.Less, bytecode.LessOrEqual, bytecode.Equal, bytecode.NotEqual,
		bytecode.Identical, bytecode.NotIdentical:
		return true
	}
	return false
}

// quickBinary runs the sequence of the opQuickBinary instruction q, at pc
// in f. It returns the next pc and true, or false having changed nothing.
// stop is set when a backward Branch observed cancellation or a stop.
func (s *vmState) quickBinary(f *vmFrame, q *vmInstr, pc int) (next int, ok, stop bool) {
	modes := q.nkill
	n := int64(modes >> 8)
	// No step check may fall on an instruction of the sequence after the
	// first, whose step the loop has charged and checked.
	if s.steps+n-1 >= s.next {
		return 0, false, false
	}
	regs := f.regs
	var x, y *value
	switch modes & 3 {
	case quickReg:
		x = &regs[q.b]
	case quickLocal:
		l := f.locs[q.b&0xffff]
		if l <= 0 || int(l) > len(f.locals) || regs[q.b>>16].kind >= valueArray {
			return 0, false, false
		}
		x = &f.locals[l-1]
	default:
		if regs[q.b>>16].kind >= valueArray {
			return 0, false, false
		}
		x = &s.prog.consts[q.b&0xffff]
	}
	switch modes >> 2 & 3 {
	case quickReg:
		y = &regs[q.c]
	case quickLocal:
		l := f.locs[q.c&0xffff]
		if l <= 0 || int(l) > len(f.locals) || regs[q.c>>16].kind >= valueArray {
			return 0, false, false
		}
		y = &f.locals[l-1]
	default:
		if regs[q.c>>16].kind >= valueArray {
			return 0, false, false
		}
		y = &s.prog.consts[q.c&0xffff]
	}
	var r int64
	var fr float64
	var cond, isBool, isFloat bool
	if x.kind == valueInt && y.kind == valueInt {
		i, j := x.integer, y.integer
		switch bytecode.BinaryOp(q.aux) {
		case bytecode.Add:
			r = i + j
			if (r > i) != (j > 0) || !s.h.inRange(r) {
				return 0, false, false
			}
		case bytecode.Subtract:
			r = i - j
			if (r < i) != (j > 0) || !s.h.inRange(r) {
				return 0, false, false
			}
		case bytecode.Multiply:
			var exact bool
			if r, exact = s.h.mulExact(i, j); !exact || !s.h.inRange(r) {
				return 0, false, false
			}
		case bytecode.Modulo:
			if j == 0 || j == -1 {
				return 0, false, false
			}
			r = i % j
		case bytecode.BitAnd:
			r = i & j
		case bytecode.BitOr:
			r = i | j
		case bytecode.BitXor:
			r = i ^ j
		case bytecode.Less:
			cond, isBool = i < j, true
		case bytecode.LessOrEqual:
			cond, isBool = i <= j, true
		case bytecode.Equal, bytecode.Identical:
			cond, isBool = i == j, true
		case bytecode.NotEqual, bytecode.NotIdentical:
			cond, isBool = i != j, true
		default:
			return 0, false, false
		}
	} else {
		// A float with a float or an integer: PHP converts the integer to
		// a double and computes in doubles; no result can leave the type.
		var g, k float64
		switch {
		case x.kind == valueFloat:
			g = x.floating
		case x.kind == valueInt:
			g = float64(x.integer)
		default:
			return 0, false, false
		}
		switch {
		case y.kind == valueFloat:
			k = y.floating
		case y.kind == valueInt:
			k = float64(y.integer)
		default:
			return 0, false, false
		}
		switch bytecode.BinaryOp(q.aux) {
		case bytecode.Add:
			fr, isFloat = g+k, true
		case bytecode.Subtract:
			fr, isFloat = g-k, true
		case bytecode.Multiply:
			fr, isFloat = g*k, true
		case bytecode.Less:
			cond, isBool = g < k, true
		case bytecode.LessOrEqual:
			cond, isBool = g <= k, true
		case bytecode.Equal:
			cond, isBool = g == k, true
		case bytecode.NotEqual:
			cond, isBool = g != k, true
		case bytecode.Identical:
			cond, isBool = x.kind == y.kind && g == k, true
		case bytecode.NotIdentical:
			cond, isBool = x.kind != y.kind || g != k, true
		default:
			return 0, false, false
		}
	}
	switch modes >> 4 & 3 {
	case quickReg:
		d := &regs[q.a]
		if d.kind >= valueArray {
			return 0, false, false
		}
		switch {
		case isBool:
			*d = value{kind: valueBool, boolean: cond}
		case isFloat:
			*d = value{kind: valueFloat, floating: fr}
		default:
			*d = value{kind: valueInt, integer: r}
		}
	case quickLocal:
		l := f.locs[q.a&0xffff]
		if l <= 0 || int(l) > len(f.locals) || regs[q.a>>16].kind >= valueArray {
			return 0, false, false
		}
		d := &f.locals[l-1]
		if d.kind >= valueArray {
			return 0, false, false
		}
		switch {
		case isBool:
			*d = value{kind: valueBool, boolean: cond}
		case isFloat:
			*d = value{kind: valueFloat, floating: fr}
		default:
			*d = value{kind: valueInt, integer: r}
		}
	default:
		if regs[q.a>>16].kind >= valueArray {
			return 0, false, false
		}
		s.steps += n - 1
		at := pc + int(n) - 1 // the Branch
		target := int(q.cache)
		if cond {
			target = int(q.kill)
		}
		if target <= at {
			f.pc = at
			if s.poll() {
				return 0, true, true
			}
		}
		return target, true, false
	}
	s.steps += n - 1
	return pc + int(n), true, false
}

// quickIncDec is IncDec on an integer local whose result register is dead.
// It reports false having changed nothing.
func (s *vmState) quickIncDec(f *vmFrame, q *vmInstr) bool {
	l := f.locs[q.b]
	if l <= 0 || int(l) > len(f.locals) || f.regs[q.a].kind >= valueArray {
		return false
	}
	slot := &f.locals[l-1]
	if slot.kind != valueInt {
		return false
	}
	i := slot.integer
	var r int64
	switch bytecode.IncDecOp(q.aux) {
	case bytecode.PreInc, bytecode.PostInc:
		r = i + 1
		if r < i || !s.h.inRange(r) {
			return false
		}
	default:
		r = i - 1
		if r > i || !s.h.inRange(r) {
			return false
		}
	}
	slot.integer = r
	return true
}
