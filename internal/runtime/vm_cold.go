package runtime

import (
	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// Instructions that are executed rarely, or only by the benchmark
// candidates, run in coldOp instead of in the instruction loop's own
// switch (W-17 stage 9B; REQ-001, REQ-025, REQ-026). The loop is one large
// function whose machine code layout moved the timing of unrelated loops
// by several percent each time a case was added or grown; keeping it to
// the instructions that run often keeps that layout stable. coldOp does
// what the case did in the loop and says how the loop goes on.
type coldAct uint8

const (
	coldBreak   coldAct = iota // leave the switch: the stop check, then advance
	coldAdvance                // go to advance directly
	coldJump                   // continue at the returned pc
	coldRaise                  // raise the returned error
	coldRet                    // return the returned value from the frame
	coldReload                 // the top frame changed: resume it after its pc
	coldStop                   // the run ended
)

// coldOp runs instruction in at pc of the top frame f.
func (s *vmState) coldOp(f *vmFrame, in *vmInstr, pc int) (coldAct, int, value, error) {
	regs := f.regs
	switch in.op {
	case opFusedCompareBranch:
		op := bytecode.BinaryOp(in.aux)
		a, b := regs[in.b], regs[in.c]
		r, ok := s.fastBinary(op, a, b)
		if !ok {
			var err error
			if r, err = s.binary(op, a, b); err != nil {
				return coldRaise, 0, value{}, err
			}
			if s.stopped() {
				return coldStop, 0, value{}, nil
			}
		}
		if err := s.setReg(regs, in.a, r); err != nil {
			return coldRaise, 0, value{}, err
		}
		// The Branch at pc+1, with its own step and location.
		pc++
		f.pc = pc
		s.steps++
		if s.steps >= s.next && s.slow() {
			return coldStop, 0, value{}, nil
		}
		br := &f.fn.quick[pc]
		target := int(br.c)
		if r.boolean {
			target = int(br.b)
		}
		if target <= pc && s.poll() {
			return coldStop, 0, value{}, nil
		}
		return coldJump, target, value{}, nil
	case bytecode.OpParamDefault:
		// RECV_INIT: the default's code is skipped for a passed argument,
		// and for a default an earlier call evaluated and cached.
		passed := int(in.a) < f.nargs && (f.call == nil || !f.call.isOmitted(in.a))
		if !passed {
			hit, err := s.cachedDefault(f, in.a)
			if err != nil {
				return coldRaise, 0, value{}, err
			}
			passed = hit
		}
		if passed {
			target := int(in.b)
			if target <= pc && s.poll() {
				return coldStop, 0, value{}, nil
			}
			return coldJump, target, value{}, nil
		}
		return coldAdvance, 0, value{}, nil
	case bytecode.OpStaticInit:
		bound, err := s.staticInit(f, in)
		if err != nil {
			return coldRaise, 0, value{}, err
		}
		if bound {
			target := int(in.b)
			if target <= pc && s.poll() {
				return coldStop, 0, value{}, nil
			}
			return coldJump, target, value{}, nil
		}
		return coldAdvance, 0, value{}, nil
	case bytecode.OpExit:
		code := 0
		if in.aux == 1 {
			n, c, err := s.exitStatus(regs[in.a])
			if err != nil {
				return coldRaise, 0, value{}, err
			}
			if c.kind != endNormal {
				return coldRaise, 0, value{}, c
			}
			if s.stopped() {
				return coldStop, 0, value{}, nil
			}
			code = n
		}
		// raise unwinds the frames of this run (vmState.exitFrames).
		return coldRaise, 0, value{}, completion{kind: endExit, code: code}
	case bytecode.OpLeave:
		var live []uint32
		if in.b != 0 {
			live = f.fn.leaveLive[in.b-1]
		}
		var carry uint32
		if in.aux == bytecode.LeaveCarry {
			carry = in.c + 1
		}
		npc, err := s.leave(f, pc, int(in.a), live, carry, value{}, false)
		if err != nil {
			f.pc = npc
			return coldRaise, 0, value{}, err
		}
		if s.poll() {
			return coldStop, 0, value{}, nil
		}
		return coldJump, npc, value{}, nil
	case bytecode.OpEndFinally:
		kind, npc, p, err := s.endFinally(f, pc)
		switch {
		case kind == pendThrow:
			return coldRaise, 0, value{}, &vmThrown{object: p.ex}
		case kind == pendReturn:
			return coldRet, 0, p.val, nil
		case kind == pendClose:
			// A generator being closed: the next finally block around
			// this one runs, or the generator ends.
			if h := through(f.fn, pc, -1); h >= 0 {
				f.pend = append(f.pend, vmPending{h: h, kind: pendClose})
				target := int(f.fn.handlers[h].target)
				if err := s.releaseDead(f, f.fn.handlers[h].live); err != nil {
					f.pc = target
					return coldRaise, 0, value{}, err
				}
				return coldJump, target, value{}, nil
			}
			s.ended = true
			s.end = completion{}
			return coldStop, 0, value{}, nil
		case kind != pendJump:
			return coldRaise, 0, value{}, err
		}
		if err != nil {
			f.pc = npc
			return coldRaise, 0, value{}, err
		}
		if s.poll() {
			return coldStop, 0, value{}, nil
		}
		return coldJump, npc, value{}, nil
	case bytecode.OpGeneratorCreate:
		// The call returns its Generator; the frame waits in it.
		if err := s.createGenerator(f, pc); err != nil {
			return coldRaise, 0, value{}, err
		}
		if s.ended || s.poll() {
			return coldStop, 0, value{}, nil
		}
		return coldReload, 0, value{}, nil
	case bytecode.OpNew:
		jump, err := s.newObject(f, in)
		if err != nil {
			return coldRaise, 0, value{}, err
		}
		if s.stopped() {
			return coldStop, 0, value{}, nil
		}
		if jump {
			if in.nkill != 0 {
				if err := s.kill(f, in); err != nil {
					return coldRaise, 0, value{}, err
				}
			}
			return coldJump, int(in.c), value{}, nil
		}
		return coldBreak, 0, value{}, nil
	}
	return coldRaise, 0, value{}, s.unsupported("the " + opcodeName(in.op) + " instruction")
}
