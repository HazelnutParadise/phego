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
	// opQuickPrologue is the start of a function: its Local instructions
	// and the Stores that receive untyped parameters without a default.
	// a is the number of Locals and b the number of Stores.
	opQuickPrologue bytecode.Opcode = 0xff04
	// opQuickArgs is [Load]... [Push]... before a Call: the variables are
	// sent as the arguments, in order. a is the number of arguments; the
	// Call itself stays an instruction of its own, which the loop runs
	// next without a new dispatch round.
	opQuickArgs bytecode.Opcode = 0xff05
	// opQuickElemGet is [Load] [Load] ArrayGet: an element of an array
	// variable read by an integer or string variable, $a[$i].
	opQuickElemGet bytecode.Opcode = 0xff06
	// opQuickThisGet is [This] PropGet: a declared property of $this read
	// through the PropGet's inline cache. a is the PropGet's destination,
	// b the This register, cache the PropGet's cache.
	opQuickThisGet bytecode.Opcode = 0xff07
	// opQuickThisSet is [This] PropSet: a declared property of $this
	// written through the PropSet's inline cache. a is the This register,
	// c the value register, aux the PropSet's aux, cache its cache.
	opQuickThisSet bytecode.Opcode = 0xff08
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
	// The prologue: Locals, then the parameter Stores.
	{
		k := 0
		for k < len(f.code) && f.code[k].op == bytecode.OpLocal && f.code[k].nkill == 0 {
			k++
		}
		m := 0
		for k+m < len(f.code) {
			in := &f.code[k+m]
			if in.op != bytecode.OpStore || in.c != 0 || in.nkill > 1 || in.nkill == 1 && f.kills[in.kill] != in.b {
				break
			}
			m++
		}
		if m > 0 && k+m >= 2 && k < quickMaxIndex && m < quickMaxIndex {
			put(0, vmInstr{op: opQuickPrologue, a: uint32(k), b: uint32(m)})
		}
	}
	for pc := range f.code {
		in := &f.code[pc]
		switch in.op {
		case bytecode.OpCall:
			// [Load]... [Push]... Call, each Push sending the register
			// the Load of the same position wrote and killing it.
			k := int(in.c)
			start := pc - 2*k
			if in.aux != 0 || k == 0 || start <= 0 || k >= quickMaxIndex {
				continue
			}
			ok := true
			for i := 0; i < k && ok; i++ {
				load, push := &f.code[start+i], &f.code[start+k+i]
				ok = load.op == bytecode.OpLoad && load.nkill == 0 && load.aux == 0 &&
					push.op == bytecode.OpPush && push.aux == 0 && push.b == 0 && push.a == load.a &&
					push.nkill == 1 && f.kills[push.kill] == load.a
				for j := 0; j < i && ok; j++ {
					ok = f.code[start+j].a != load.a
				}
			}
			if ok && (quick == nil || quick[start].op == f.code[start].op) {
				put(start, vmInstr{op: opQuickArgs, a: uint32(k)})
			}
		case bytecode.OpThis:
			if in.aux != 0 || in.nkill != 0 || pc+1 >= len(f.code) {
				continue
			}
			next := &f.code[pc+1]
			if next.op != bytecode.OpPropGet || next.b != in.a || next.a == in.a || next.cache == 0 ||
				next.nkill != 1 || f.kills[next.kill] != in.a {
				continue
			}
			if quick != nil && (quick[pc].op != in.op || quick[pc+1].op != next.op) {
				continue
			}
			put(pc, vmInstr{op: opQuickThisGet, a: next.a, b: in.a, cache: next.cache})
		case bytecode.OpPropSet:
			// [This] PropSet on $this, killing only the This register and
			// the value register.
			if pc == 0 || in.cache == 0 || in.c == in.a {
				continue
			}
			prev := &f.code[pc-1]
			if prev.op != bytecode.OpThis || prev.aux != 0 || prev.nkill != 0 || prev.a != in.a || !killed(in, in.a) {
				continue
			}
			own := true
			for _, k := range f.kills[in.kill : in.kill+uint32(in.nkill)] {
				own = own && (k == in.a || k == in.c)
			}
			if !own || quick != nil && (quick[pc-1].op != prev.op || quick[pc].op != in.op) {
				continue
			}
			put(pc-1, vmInstr{op: opQuickThisSet, a: in.a, c: in.c, aux: in.aux, cache: in.cache})
		case bytecode.OpArrayGet:
			// [Load container] [Load key] ArrayGet, a plain read that
			// kills both registers.
			if pc < 2 || in.aux != 0 || in.a >= quickMaxIndex || in.b == in.c || in.a == in.b || in.a == in.c || !killed(in, in.b) || !killed(in, in.c) {
				continue
			}
			lc, lk := &f.code[pc-2], &f.code[pc-1]
			if lc.op != bytecode.OpLoad || lk.op != bytecode.OpLoad || lc.a != in.b || lk.a != in.c ||
				lc.nkill != 0 || lk.nkill != 0 || lc.aux != 0 || lk.aux != 0 ||
				lc.a >= quickMaxIndex || lk.a >= quickMaxIndex || lc.b >= quickMaxIndex || lk.b >= quickMaxIndex {
				continue
			}
			if quick != nil && (quick[pc-2].op != lc.op || quick[pc-1].op != lk.op) {
				continue
			}
			put(pc-2, vmInstr{op: opQuickElemGet, a: in.a, b: lc.b | lc.a<<16, c: lk.b | lk.a<<16})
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
	// The result is one of r, fr and cond, as kind says; the other two
	// stay zero, so one store writes the value whatever its kind.
	var r int64
	var fr float64
	var cond bool
	kind := valueInt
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
			cond, kind = i < j, valueBool
		case bytecode.LessOrEqual:
			cond, kind = i <= j, valueBool
		case bytecode.Equal, bytecode.Identical:
			cond, kind = i == j, valueBool
		case bytecode.NotEqual, bytecode.NotIdentical:
			cond, kind = i != j, valueBool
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
			fr, kind = g+k, valueFloat
		case bytecode.Subtract:
			fr, kind = g-k, valueFloat
		case bytecode.Multiply:
			fr, kind = g*k, valueFloat
		case bytecode.Less:
			cond, kind = g < k, valueBool
		case bytecode.LessOrEqual:
			cond, kind = g <= k, valueBool
		case bytecode.Equal:
			cond, kind = g == k, valueBool
		case bytecode.NotEqual:
			cond, kind = g != k, valueBool
		case bytecode.Identical:
			cond, kind = x.kind == y.kind && g == k, valueBool
		case bytecode.NotIdentical:
			cond, kind = x.kind != y.kind || g != k, valueBool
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
		*d = value{kind: kind, boolean: cond, integer: r, floating: fr}
	case quickLocal:
		l := f.locs[q.a&0xffff]
		if l <= 0 || int(l) > len(f.locals) || regs[q.a>>16].kind >= valueArray {
			return 0, false, false
		}
		d := &f.locals[l-1]
		if d.kind >= valueArray {
			return 0, false, false
		}
		*d = value{kind: kind, boolean: cond, integer: r, floating: fr}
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

// quickPrologue runs the Locals and parameter Stores at the start of f's
// function, q.a and q.b of them. It reports false when a Store would not
// take its plain path, having set only location registers, which the
// Locals then set again to the same values.
func (s *vmState) quickPrologue(f *vmFrame, q *vmInstr) bool {
	k, m := int(q.a), int(q.b)
	if s.steps+int64(k+m)-1 >= s.next {
		return false
	}
	code := f.fn.code
	for i := 0; i < k; i++ {
		f.locs[code[i].a] = int32(code[i].b) + 1
	}
	stores := code[k : k+m]
	for i := range stores {
		in := &stores[i]
		l := f.locs[in.a]
		if l <= 0 || int(l) > len(f.locals) || f.locals[l-1].kind >= valueArray || f.regs[in.b].kind >= valueArray {
			return false
		}
	}
	for i := range stores {
		in := &stores[i]
		v := f.regs[in.b]
		if v.kind == valueUndefined {
			v = nullValue()
		}
		f.locals[f.locs[in.a]-1] = v
	}
	s.steps += int64(k+m) - 1
	return true
}

// quickArgs sends the q.a variables that the Loads at pc read as the
// arguments of the Call after the Pushes. It returns the number of
// instructions before the Call, whose step it has charged as well, or 0
// having changed nothing: a variable that is undefined, a reference or
// holds an array or object takes the plain path, as does a register with
// something to release.
func (s *vmState) quickArgs(f *vmFrame, q *vmInstr, pc int) int {
	k := int(q.a)
	if s.steps+int64(2*k) >= s.next {
		return 0
	}
	loads := f.fn.code[pc : pc+k]
	for i := range loads {
		in := &loads[i]
		l := f.locs[in.b]
		if l <= 0 || int(l) > len(f.locals) || f.regs[in.a].kind >= valueArray {
			return 0
		}
		if kind := f.locals[l-1].kind; kind == valueUndefined || kind >= valueArray {
			return 0
		}
	}
	for i := range loads {
		s.args = append(s.args, f.locals[f.locs[loads[i].b]-1])
	}
	s.steps += int64(2 * k)
	return 2 * k
}

// quickElemGet reads the element of an array variable that an integer
// variable names into register q.a. It reports false, having changed
// nothing, unless the read takes its plain path with nothing to release:
// an array of this run that is not behind a reference, an integer or
// string key that exists, and a scalar element.
func (s *vmState) quickElemGet(f *vmFrame, q *vmInstr) bool {
	if s.steps+2 >= s.next {
		return false
	}
	regs := f.regs
	lc, lk := f.locs[q.b&0xffff], f.locs[q.c&0xffff]
	if lc <= 0 || int(lc) > len(f.locals) || lk <= 0 || int(lk) > len(f.locals) ||
		regs[q.b>>16].kind >= valueArray || regs[q.c>>16].kind >= valueArray || regs[q.a].kind >= valueArray {
		return false
	}
	c, k := &f.locals[lc-1], &f.locals[lk-1]
	h := s.h
	if c.kind != valueArray || c.array == nil || c.array.owner != h || h.closed {
		return false
	}
	key, plain := h.plainKey(k)
	if !plain {
		return false
	}
	arr := c.array
	b, ok := arr.lookup(key)
	if !ok || b.val.kind >= valueArray {
		return false
	}
	// The Load takes an owner of the array and the ArrayGet's kill list
	// drops it again, which leaves the count as it was and buffers the
	// array as a possible cycle root (heap.release).
	if arr != h.rootedArray {
		h.possibleRoot(arr)
		h.rootedArray = arr
	}
	regs[q.a] = b.val
	s.steps += 2
	return true
}

// quickThis runs opQuickThisGet or opQuickThisSet.
func (s *vmState) quickThis(f *vmFrame, q *vmInstr) bool {
	if q.op == opQuickThisGet {
		return s.quickThisGet(f, q)
	}
	return s.quickThisSet(f, q)
}

// quickThisGet reads a declared property of $this into register q.a, as
// This and a PropGet that hits its inline cache do. It reports false,
// having changed nothing, unless both take their plain path: $this is an
// object of this run, the cache matches its class and the frame's scope,
// the property holds a value that is not an array, object or reference
// target of those kinds, and the registers hold nothing to release. This
// takes an owner of $this and the PropGet's kill list drops it again,
// which leaves the count as it was and buffers $this as a possible cycle
// root (heap.release); quickThisGet buffers it the same way. The This
// register is dead after the PropGet and is not written.
func (s *vmState) quickThisGet(f *vmFrame, q *vmInstr) bool {
	if s.steps+1 >= s.next {
		return false
	}
	this, h := f.this, s.h
	if this == nil || h.closed || f.regs[q.b].kind >= valueArray || f.regs[q.a].kind >= valueArray ||
		!h.owned(&value{kind: valueObject, object: this}) {
		return false
	}
	c := s.cacheOf(q)
	if !c.readable || c.class != this.class || c.scope != f.scope || this.lazy != nil {
		return false
	}
	v := this.props.declared[c.slot]
	if v.kind == valueUndefined {
		return false
	}
	if v.kind == valueReference {
		v = v.ref.target
	}
	if v.kind >= valueArray {
		return false
	}
	f.regs[q.a] = v
	if this != h.rootedObject {
		h.possibleRoot(this)
		h.rootedObject = this
	}
	s.steps++
	return true
}

// quickThisSet writes register q.c to a declared property of $this, as This
// and a PropSet that takes its cached path do. It reports false, having
// changed nothing, unless both take their plain path with nothing to
// release: $this is an object of this run, the cache matches its class and
// the frame's scope and says the property may be written directly, the
// property holds a scalar and is not a reference, the value is a scalar its
// type takes, and the This register holds nothing to release. The owner
// This takes and the kill drops leave the count as it was and buffer $this
// as a possible cycle root, which quickThisSet does too; the value register
// holds a scalar, so its kill does nothing. The This register is dead
// after the PropSet and is not written.
func (s *vmState) quickThisSet(f *vmFrame, q *vmInstr) bool {
	if s.steps+1 >= s.next {
		return false
	}
	this, h := f.this, s.h
	v := f.regs[q.c]
	if mode := bytecode.AuxMemberMode(q.aux); mode != 0 && (mode == bytecode.MemberBindRef || v.kind != valueInt) {
		return false
	}
	if this == nil || h.closed || f.regs[q.a].kind >= valueArray || v.kind == valueUndefined || v.kind >= valueArray ||
		!h.owned(&value{kind: valueObject, object: this}) {
		return false
	}
	c := s.cacheOf(q)
	if !c.writable || c.class != this.class || c.scope != f.scope || this.lazy != nil {
		return false
	}
	slot := &this.props.declared[c.slot]
	if slot.kind == valueUndefined || slot.kind >= valueArray || c.typ != "" && !vmTypeAccepts(c.typ, v) {
		return false
	}
	*slot = v
	if this != h.rootedObject {
		h.possibleRoot(this)
		h.rootedObject = this
	}
	s.steps++
	return true
}
