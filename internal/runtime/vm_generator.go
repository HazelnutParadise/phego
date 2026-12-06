package runtime

import (
	"errors"
	"strconv"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// W-17 stage 8: REQ-001, REQ-016, REQ-025, REQ-026; T-029..T-032.
// Generators (Zend/zend_generators.c).
//
// The Generator class and the iterator interfaces are immutable and shared
// between requests. A Generator object, its suspended frame, the values it
// yielded, the value sent in and the generator it delegates to belong to
// the run that created it.
//
// A call of a generator function receives its parameters like any call and
// stops at GeneratorCreate (ZEND_GENERATOR_CREATE): the frame moves out of
// the value, location and element stacks into storage of its own and the
// Generator object is the call's result. A resume pushes that frame as the
// bottom frame of a nested run; Yield ends the run with the frame taken off
// the stack again, at the instruction it suspended at.
//
// Delegation (yield from a generator) follows PHP's tree without its
// caches: each generator names the generator it delegates to (from), and
// the one that runs is the innermost of that chain that has not finished
// (current).

// vmGenerator is what a Generator object holds (zend_generator).
type vmGenerator struct {
	// obj is the Generator object that holds this (not an owner).
	obj *object
	fn  *vmFunction
	// frame is the suspended frame (its pc names the GeneratorCreate,
	// Yield or YieldFrom it stopped at), or nil once the generator has
	// finished or was closed.
	frame *vmFrame
	// value and key are what it yielded last (undefined before the first
	// yield); largest is largest_used_integer_key.
	value, key value
	largest    int64
	// send is the register plus one that receives the value sent in
	// (send_target), zero when the generator has none.
	send uint32
	// retval is the value it returned; hasRet, with the flags below, says
	// it returned.
	retval value
	// values is the array or the iterator a yield from walks
	// (generator->values), with the array position or the iterator's
	// index in pos.
	values value
	pos    int64
	// from is the generator this one delegates to (an owner), or nil.
	from *object
	// The flags of zend_generator, and via, the method of Generator that
	// resumes it (for backtraces), side by side: a Generator object's
	// storage stays in its allocation size class.
	running, forced, doInit, atFirst, hasRet bool
	via                                      uint8
	// throwIn is an exception to throw into the generator at its
	// suspension point when it is resumed (Generator::throw), owned.
	throwIn *object
	// exitIn is the status plus one of an exit that left the generator
	// this one yields from: it is resumed to be unwound by that exit
	// (stage 8B), or zero.
	exitIn int
	// viaArgs are the arguments of via, borrowed while it runs.
	viaArgs []value
	// calls and args are the calls the frame had started and not made
	// when it suspended, and the arguments it had pushed for them, owned:
	// a yield can sit among a call's arguments, and PHP's frame keeps its
	// call chain (zend_generator_freeze_call_stack). Each call's base is
	// relative to args.
	calls []vmPendingCall
	args  []value
}

// genSuspendCalls moves the calls frame f, the top frame, started and has
// not made, with their arguments, off the run's stacks into g.
func (s *vmState) genSuspendCalls(g *vmGenerator, f *vmFrame) {
	depth := len(s.frames)
	i := len(s.calls)
	for i > 0 && s.calls[i-1].depth >= depth {
		i--
	}
	if i < len(s.calls) {
		g.calls = append(g.calls[:0], s.calls[i:]...)
		for k := range g.calls {
			g.calls[k].base -= f.argBase
		}
		clear(s.calls[i:])
		s.calls = s.calls[:i]
	}
	if len(s.args) > f.argBase {
		g.args = append(g.args[:0], s.args[f.argBase:]...)
		clear(s.args[f.argBase:])
		s.args = s.args[:f.argBase]
	}
}

// genResumeCalls puts the calls and arguments g suspended with back on the
// run's stacks for its frame, now the top frame.
func (s *vmState) genResumeCalls(g *vmGenerator, f *vmFrame) {
	f.argBase = len(s.args)
	if len(g.args) > 0 {
		s.args = append(s.args, g.args...)
		clear(g.args)
		g.args = g.args[:0]
	}
	if len(g.calls) > 0 {
		for _, c := range g.calls {
			c.base += f.argBase
			c.depth = len(s.frames)
			s.calls = append(s.calls, c)
		}
		clear(g.calls)
		g.calls = g.calls[:0]
	}
}

// genReleaseCalls frees the calls g suspended with, innermost first, each
// with its arguments in order, its object, its extra named arguments and
// its Closure (cleanup_unfinished_calls), then any argument left.
func genReleaseCalls(g *vmGenerator, rel func(value)) {
	end := len(g.args)
	for k := len(g.calls) - 1; k >= 0; k-- {
		c := g.calls[k]
		g.calls[k] = vmPendingCall{}
		if c.base >= 0 && c.base <= end {
			for _, v := range g.args[c.base:end] {
				rel(v)
			}
			clear(g.args[c.base:end])
			end = c.base
		}
		if c.this != nil {
			if c.ctor {
				c.this.destructorCalled = true
			}
			rel(value{kind: valueObject, object: c.this})
		}
		rel(c.named)
		if c.closure != nil {
			rel(value{kind: valueObject, object: c.closure})
		}
	}
	g.calls = g.calls[:0]
	for _, v := range g.args[:end] {
		rel(v)
	}
	clear(g.args)
	g.args = g.args[:0]
}

// The methods of Generator the VM implements (methodSpec.native), after
// the methods of the exception classes.
const (
	genRewind uint8 = excGetSeverity + 1 + iota
	genValid
	genCurrent
	genKey
	genNext
	genSend
	genThrow
	genGetReturn
	genDebugInfo
)

var genNames = [...]string{genRewind - genRewind: "rewind", genValid - genRewind: "valid", genCurrent - genRewind: "current",
	genKey - genRewind: "key", genNext - genRewind: "next", genSend - genRewind: "send", genThrow - genRewind: "throw",
	genGetReturn - genRewind: "getReturn", genDebugInfo - genRewind: "__debugInfo"}

// isGeneratorNative reports a native kind of a method of Generator.
func isGeneratorNative(kind uint8) bool { return kind >= genRewind && kind <= genDebugInfo }

// traversableBuiltin is PHP's Traversable interface.
var traversableBuiltin = &class{name: "Traversable", schema: &classSchema{classSpec: classSpec{name: "Traversable", isInterface: true}}}

// iteratorBuiltin and iteratorAggregateBuiltin are PHP's Iterator and
// IteratorAggregate interfaces, whose methods carry tentative return
// types.
var iteratorBuiltin, iteratorAggregateBuiltin = func() (*class, *class) {
	abstract := func(name, ret string) methodSpec {
		return methodSpec{name: name, visibility: publicAccess, abstract: true, returnType: ret, tentative: true}
	}
	it, err := buildClass(classSpec{name: "Iterator", isInterface: true, interfaces: []*class{traversableBuiltin}, methods: []methodSpec{
		abstract("current", "mixed"), abstract("next", "void"), abstract("key", "mixed"), abstract("valid", "bool"), abstract("rewind", "void"),
	}})
	if err != nil {
		panic(err)
	}
	agg, err := buildClass(classSpec{name: "IteratorAggregate", isInterface: true, interfaces: []*class{traversableBuiltin}, methods: []methodSpec{
		abstract("getIterator", "Traversable"),
	}})
	if err != nil {
		panic(err)
	}
	return it, agg
}()

// generatorBuiltin is PHP's Generator class: final, never instantiated by
// new and never cloned. Its destructor runs the finally blocks of a
// suspended generator (zend_generator_dtor_storage).
var generatorBuiltin = func() *class {
	m := func(kind uint8, ret string) methodSpec {
		call := func(*heap, value, []value) (value, error) {
			return value{}, errors.New("a method of Generator was called outside the VM")
		}
		return methodSpec{name: genNames[kind-genRewind], visibility: publicAccess, native: kind, returnType: ret, call: call}
	}
	c, err := buildClass(classSpec{name: "Generator", final: true, noDynamic: true, interfaces: []*class{iteratorBuiltin},
		methods: []methodSpec{m(genRewind, "void"), m(genValid, "bool"), m(genCurrent, "mixed"), m(genKey, "mixed"), m(genNext, "void"),
			m(genSend, "mixed"), m(genThrow, "mixed"), m(genGetReturn, "mixed"), m(genDebugInfo, "array")},
		destructor: func(h *heap, this value) error {
			if h.vm == nil || this.kind != valueObject || this.object.gen == nil {
				return nil
			}
			return generatorDestroy(h.vm, this.object)
		}})
	if err != nil {
		panic(err)
	}
	return c
}()

// generatorDestroy is (*vmState).destroyGenerator, set at init: the
// class's destructor cannot name it directly without an initialization
// cycle through the throwable classes.
var generatorDestroy func(*vmState, *object) error

func init() { generatorDestroy = (*vmState).destroyGenerator }

// builtinMethodOrder is the declaration order of the methods of the
// internal classes whose order PHP's messages show.
var builtinMethodOrder = map[*class][]string{
	iteratorBuiltin:          {"current", "next", "key", "valid", "rewind"},
	iteratorAggregateBuiltin: {"getiterator"},
	generatorBuiltin:         {"rewind", "valid", "current", "key", "next", "send", "throw", "getreturn", "__debuginfo"},
}

// iterationClass returns the built-in class of the iteration interfaces
// and Generator by lower-case name, or nil.
func iterationClass(lower string) *class {
	switch lower {
	case "traversable":
		return traversableBuiltin
	case "iterator":
		return iteratorBuiltin
	case "iteratoraggregate":
		return iteratorAggregateBuiltin
	case "generator":
		return generatorBuiltin
	}
	return nil
}

// registerIteration registers Generator and the iterator interfaces with
// the run, once.
func (s *vmState) registerIteration() error {
	if s.generatorClass {
		return nil
	}
	for _, c := range [...]*class{traversableBuiltin, iteratorBuiltin, iteratorAggregateBuiltin, generatorBuiltin} {
		if s.h.classes[phpNameLower(c.name)] == nil {
			if err := s.h.registerClass(c); err != nil {
				return err
			}
		}
	}
	s.generatorClass = true
	return nil
}

// vmGenSplitStorage gives a generator's frame separate blocks for its
// registers and its locals. The layout benchmark measures it against the
// one block a generator gets (engineering/decisions/W-17-vm.md, stage 8).
var vmGenSplitStorage = false

// createGenerator is ZEND_GENERATOR_CREATE at pc of the top frame f: the
// frame moves into a new Generator object, which becomes the result of
// the call that entered it.
func (s *vmState) createGenerator(f *vmFrame, pc int) error {
	if f.generator != nil || !f.fn.generator {
		return s.internal("GeneratorCreate in a frame that is not a generator function's call")
	}
	if err := s.registerIteration(); err != nil {
		return err
	}
	v, err := s.h.newObjectShell(generatorBuiltin)
	if err != nil {
		return err
	}
	o := v.object
	gf := new(vmFrame)
	*gf = *f
	if vmGenSplitStorage {
		gf.regs = append([]value(nil), f.regs...)
		gf.locals = append([]value(nil), f.locals...)
	} else {
		// One block for the registers and the locals, as the value
		// stack's window had them.
		vals := make([]value, len(f.regs)+len(f.locals))
		copy(vals, f.regs)
		copy(vals[len(f.regs):], f.locals)
		gf.regs, gf.locals = vals[:len(f.regs)], vals[len(f.regs):]
	}
	gf.locs = append([]int32(nil), f.locs...)
	gf.elems = make([]*value, len(f.elems))
	// A generator's frame runs the shared code: the run's copy belongs
	// to the run.
	gf.run = f.fn.quick
	gf.pc, gf.dest, gf.boundary, gf.generator = pc, 0, false, o
	gf.freshV, gf.freshL, gf.freshE = false, false, false
	gf.argBase, gf.pend, gf.leaving = 0, nil, false
	o.gen = &vmGenerator{obj: o, fn: f.fn, frame: gf, largest: -1}
	// The frame's values now belong to the generator: the window is given
	// back without releasing them.
	clear(f.regs)
	s.releaseWindow(f)
	f.this, f.closure, f.extra, f.call, f.via = nil, nil, nil, nil, 0
	f.freshV, f.freshL, f.freshE = false, false, false
	dest := f.dest
	boundary := len(s.frames) == s.floor
	s.frames = s.frames[:len(s.frames)-1]
	var outer *class
	if n := len(s.frames); n > 0 {
		outer = s.frames[n-1].called
	}
	s.h.currentCalledScope = outer
	v.object.refcount++
	if boundary {
		// The call was a nested run's (getIterator, a callback): it ends
		// with the Generator as its result.
		s.ended = true
		s.end = completion{kind: endReturn, value: v, returnOwned: true}
		return nil
	}
	caller := s.frames[len(s.frames)-1]
	old := caller.regs[dest]
	caller.regs[dest] = v
	return s.releaseValue(old)
}

// genCurrent is zend_generator_get_current: the generator that runs when
// g is resumed, the innermost one of its delegation chain that has not
// finished. A delegate that finished meanwhile hands its return value to
// the generator that yielded from it (zend_generator_update_current), or,
// when it has none, that generator gets a ClosedGeneratorException thrown
// in.
func (s *vmState) genCurrent(g *vmGenerator) *vmGenerator {
	return s.genCurrentAfter(g, false)
}

// genCurrentAfter is genCurrent; with failing an exception is already on
// its way into the generator that yielded from a delegate that died, and
// no ClosedGeneratorException is made for it.
func (s *vmState) genCurrentAfter(g *vmGenerator, failing bool) *vmGenerator {
	cur := g
	for cur.from != nil {
		inner := cur.from.gen
		if inner.frame != nil {
			cur = inner
			continue
		}
		// The delegate is done: cur goes on after its yield from.
		from := cur.from
		cur.from = nil
		if inner.hasRet {
			if cur.frame != nil {
				retain(inner.value)
				_ = s.releaseValue(cur.value)
				cur.value = inner.value
				if r := cur.frame.fn.code[cur.frame.pc]; r.a < uint32(len(cur.frame.regs)) {
					retain(inner.retval)
					_ = s.setReg(cur.frame.regs, r.a, inner.retval)
					_ = s.releaseValue(inner.retval)
				}
			}
		} else if cur.frame != nil && cur.throwIn == nil && !failing {
			ex, ok, _ := s.thrownObject(&Throwable{"ClosedGeneratorException", "Generator yielded from aborted, no return value available"})
			if ok {
				cur.throwIn = ex
			}
		}
		_ = s.releaseObject(from)
		if cur.throwIn != nil && !g.running && !cur.running {
			// The exception is thrown in at once, and g goes on
			// (zend_generator_update_current resumes it).
			if err := s.genResume(g.obj); err != nil && s.genRun().genErr == nil {
				s.gens.genErr = err
			}
			return s.genCurrent(g)
		}
		break
	}
	return cur
}

// genCur is genCurrent with the error of a resume it made.
func (s *vmState) genCur(g *vmGenerator) (*vmGenerator, error) {
	c := s.genCurrent(g)
	gr := s.gens
	if gr == nil || gr.genErr == nil {
		return c, nil
	}
	err := gr.genErr
	gr.genErr = nil
	return c, err
}

// genEnsureInit is zend_generator_ensure_initialized: a generator that
// has not yielded yet runs to its first yield.
func (s *vmState) genEnsureInit(o *object) error {
	g := o.gen
	if genNeedsInit(g) {
		if err := s.genResume(o); err != nil {
			return err
		}
		g.atFirst = true
	}
	return nil
}

// vmResumeState is where a zend_generator_resume is: og is the generator
// the resume was made for, g the one whose frame runs next and delegator
// the one whose do-init flag the next step reads.
type vmResumeState struct {
	og, g, delegator *vmGenerator
}

// genResume is zend_generator_resume with each frame run as a nested run:
// the resumes the runtime makes from Go (a destructor, a delegate that
// died, argument unpacking, a yield from over an IteratorAggregate).
func (s *vmState) genResume(orig *object) error {
	r := vmResumeState{og: orig.gen}
	run, err := s.genResumeNext(&r, nil)
	for run && err == nil {
		out, fetched, ferr := s.runGenerator(r.g, r.og)
		if fetched || ferr != nil {
			return ferr
		}
		run, err = s.genResumeNext(&r, &out)
	}
	return err
}

// genResumeNext is one step of zend_generator_resume r: with out nil it
// starts it, otherwise out is how the run of r.g's frame ended. It reports
// true when r.g's frame runs next; otherwise the resume is over, with err
// as its error.
func (s *vmState) genResumeNext(r *vmResumeState, out *completion) (bool, error) {
	og, g := r.og, r.g
	var err error
	if out == nil {
		if genPlain(og) && (s.gens == nil || s.gens.genErr == nil) {
			// A generator that yields from nothing: genCur is the
			// generator itself and makes no resume, so it runs, as its own
			// delegator, which has no do-init flag.
			r.g, r.delegator = og, og
			og.atFirst = false
			return true, nil
		}
		if g, err = s.genCur(og); err != nil {
			return false, err
		}
		if g.frame == nil {
			return false, nil
		}
		r.delegator = og
	} else {
		switch o := out; {
		case o.kind == endThrow || o.kind == endExit || o.kind == endFatal || o.kind == endInternal || o.kind == endLimit || o.kind == endCancel:
			if g == og || o.kind != endThrow && o.kind != endExit {
				return false, *o
			}
			if o.kind == endExit {
				// exit in a delegate goes on through the generators that
				// yield from it, as PHP throws its unwind_exit into each
				// (zend_generator_resume): they are closed without their
				// finally blocks.
				if g = s.genCurrentAfter(og, true); g.frame == nil {
					return false, *o
				}
				g.exitIn = o.code + 1
				r.delegator = og
				break
			}
			// The delegate failed: the exception is thrown into the
			// generator that yielded from it.
			var t *vmThrown
			if !errors.As(o.err, &t) || t.object == nil {
				return false, *o
			}
			if g = s.genCurrentAfter(og, true); g.frame == nil {
				return false, *o
			}
			if g.throwIn != nil {
				_ = s.releaseObject(g.throwIn)
			}
			g.throwIn, t.object = t.object, nil
			r.delegator = og
		case o.kind != endNormal && o.kind != endReturn:
			return false, *o
		case g.frame != nil && g.frame.fn.code[g.frame.pc].op == bytecode.OpYieldFrom:
			// yield from was used: resume what it delegates to.
			r.delegator = g
			if g, err = s.genCur(og); err != nil {
				return false, err
			}
		case g != og && g.hasRet:
			r.delegator = og
			if g, err = s.genCur(og); err != nil {
				return false, err
			}
		default:
			return false, nil
		}
	}
	r.g = g
	if g.running {
		return false, &Throwable{"Error", "Cannot resume an already running generator"}
	}
	if d := r.delegator; d.doInit {
		d.doInit = false
		if g.value.kind != valueUndefined {
			// An already initialized delegate is not advanced on the
			// first resumption.
			return false, nil
		}
	}
	og.atFirst = false
	return true, nil
}

// genFetchDelegated is zend_generator_get_next_delegated_value at the start
// of a resume of g, whose frame genPush has put on the stack, so that the
// methods of the iterator it yields from see it in a backtrace. It reports
// true when the array or iterator gave the next element: the resume is
// then over without the frame running. An exception or an exit the
// iterator raised is thrown into g, or unwinds it, at its yield from; any
// other error ends the resume.
func (s *vmState) genFetchDelegated(g *vmGenerator) (bool, error) {
	if g.values.kind == valueUndefined || g.throwIn != nil || g.exitIn != 0 {
		return false, nil
	}
	more, err := s.genNextDelegated(g)
	if err == nil || more {
		return more, err
	}
	if code, ok := exitCodeOf(err); ok {
		g.exitIn = code + 1
		return false, nil
	}
	ex, ok, _ := s.thrownObject(err)
	if !ok {
		return false, err
	}
	g.throwIn = ex
	return false, nil
}

// exitCodeOf reports the status of an exit that err is. It is a function
// of its own so that callers on the paths of the loop do not hold a
// completion in their frames.
//
//go:noinline
func exitCodeOf(err error) (int, bool) {
	var c completion
	if errors.As(err, &c) && c.kind == endExit {
		return c.code, true
	}
	return 0, false
}

// genEnterCheck is what a resume checks before a generator's frame runs:
// the frame limit, and the nesting of resumes, which PHP makes on the C
// stack (zend_generator_resume calls the executor).
// The error is the completion the resume ends with; the large completion
// does not travel the path where nothing fails.
func (s *vmState) genEnterCheck() error {
	x := s.x
	if depth := len(x.frames) - 1 + len(s.frames); depth+1 > x.limits.depth {
		return x.fail(endLimit, limitHit("frames", x.limits.depth, depth, 1))
	}
	if s.nesting >= vmMaxNesting {
		return completion{kind: endThrow, err: &Throwable{"Error", "Maximum call stack size of 8339456 bytes (zend.max_allowed_stack_size - zend.reserved_stack_size) reached. Infinite recursion?"}}
	}
	return nil
}

// genPush puts the frame of g on the stack for a resume made for orig. A
// delegate runs above the frames of the generators that yield from it,
// suspended at their yield from, as PHP links them for the backtrace
// (zend_generator_check_placeholder_frame): the outermost one shows the
// method of Generator that resumed it. It returns the depth below those
// frames, and g is running. The calls the frame suspended with go back on
// the stacks afterwards (genResumeCalls), after the delegated value, as
// zend_generator_resume restores the frozen call stack.
func (s *vmState) genPush(g, orig *vmGenerator) int {
	gf := g.frame
	gf.boundary = true
	gf.via = 0
	base := len(s.frames)
	for x := orig; x != g && x != nil && x.frame != nil; {
		x.frame.via = 0
		if x == orig {
			x.frame.via = orig.via
		}
		x.frame.leaving = false
		s.frames = append(s.frames, x.frame)
		if x.from == nil {
			break
		}
		x = x.from.gen
	}
	if g == orig && orig.via != 0 {
		gf.via = orig.via
	}
	s.frames = append(s.frames, gf)
	if s.h.currentCalledScope != gf.called {
		s.h.currentCalledScope = gf.called
	}
	g.running = true
	return base
}

// genPop ends the run of g's frame that genPush began at depth base and
// that ended with *out, which becomes how the run ended; out nil says it
// yielded, and its frame is off the stack already. A generator that did
// not suspend keeps what it returned and its frame goes
// (zend_generator_close), with its values released when release says so.
// The frames of its delegators leave the stack as they were.
func (s *vmState) genPop(g *vmGenerator, out *completion, base int, release bool) {
	g.running = false
	gf := g.frame
	gf.resumed = false
	if out != nil {
		if out.kind == endReturn {
			g.retval, g.hasRet = out.value, true
			if !out.returnOwned {
				retain(g.retval)
			}
			*out = completion{kind: endReturn}
		}
		// The frames a nested run left above the generator's (a stop).
		for len(s.frames) >= s.floor && len(s.frames) > 0 && s.frames[len(s.frames)-1] != gf {
			if err := s.popLeaving(release); err != nil && release {
				*out = s.genFold(*out, err)
			}
		}
		if len(s.frames) > 0 && s.frames[len(s.frames)-1] == gf {
			t := s.thrownOf(*out)
			s.throwing = t
			err := s.pop(release)
			if t != nil && s.throwing != t {
				// A destructor's exception became the current one.
				*out = completion{kind: endThrow, err: &vmThrown{object: s.throwing}}
			}
			s.throwing = nil
			if err != nil && release {
				*out = s.genFold(*out, err)
			}
		}
		g.frame = nil
	}
	if len(s.frames) > base {
		clear(s.frames[base:])
		s.frames = s.frames[:base]
	}
}

// releasesOn reports the ends after which a frame's values are released:
// normal ends, returns, throws and exits (callInScope); fatal errors and
// host stops keep them for request teardown.
func releasesOn(kind endKind) bool {
	return kind == endNormal || kind == endReturn || kind == endThrow || kind == endExit
}

// runGenerator runs g's frame from where it is suspended until it yields,
// returns or an exception or exit leaves it, as a nested run. orig is the
// generator the resume was made for, whose method (orig.via) a backtrace
// shows below the frame.
// fetched says the frame did not run because the array or iterator g
// yields from gave the next element, and err is an error that ended the
// resume before the frame ran.
func (s *vmState) runGenerator(g, orig *vmGenerator) (out completion, fetched bool, err error) {
	if err := s.genEnterCheck(); err != nil {
		return err.(completion), false, nil
	}
	s.nesting++
	throwing := s.throwing
	s.throwing = nil
	base := s.genPush(g, orig)
	gf := g.frame
	if fetched, err := s.genFetchDelegated(g); fetched || err != nil {
		s.genPop(g, nil, base, false)
		s.throwing = throwing
		s.nesting--
		return completion{}, fetched, err
	}
	s.genResumeCalls(g, gf)
	ended, end, floor := s.ended, s.end, s.floor
	s.ended, s.end = false, completion{}
	s.floor = len(s.frames)
	switch {
	case g.throwIn != nil:
		// Thrown in at the instruction the generator is suspended at, as
		// if that yield had thrown it.
		ex := g.throwIn
		g.throwIn = nil
		if g.values.kind != valueUndefined {
			_ = s.releaseValue(g.values)
			g.values = value{}
		}
		if s.throwObject(ex) {
			s.loop()
		}
	case g.exitIn != 0:
		// An exit that left a delegate unwinds this generator too.
		code := g.exitIn - 1
		g.exitIn = 0
		s.exitFrames(code)
	default:
		gf.pc++
		s.loop()
	}
	out = s.end
	if s.suspended {
		s.suspended = false
		s.genPop(g, nil, base, false)
		out = completion{}
	} else {
		s.genPop(g, &out, base, releasesOn(out.kind))
	}
	s.ended, s.end, s.floor = ended, end, floor
	s.throwing = throwing
	s.nesting--
	return out, false, nil
}

// W-17 stage 8B: the resumes an instruction makes run in its own loop.
// The generator's frame goes on the frame stack above the instruction's
// frame, the loop runs it like any frame, and when the frame yields,
// returns or is left by an exception or exit, the loop takes it off and
// goes on with the resume (genLeft): with the next generator's frame, or
// with the instruction, which finishes from where it stopped without
// another step. No nested run is made, so no Go stack is used per
// resume and nothing of the loop's state is saved and restored. The
// nesting PHP counts on the C stack is counted all the same.

// vmResume is an instruction of the loop that resumes a generator: what
// it holds while the generator runs and how far it got. It stays on the
// run's stack of resumes from the instruction's first resume until the
// instruction finishes, so resumes that PHP code makes meanwhile go above
// it; the records are reused by depth, as frame objects are.
type vmResume struct {
	kind uint8
	// phase is how far the instruction got (genMethod).
	phase uint8
	// init says the running resume is zend_generator_ensure_initialized's,
	// after which the generator is at its first yield; done that the
	// resume is over and the instruction finishes; byRef is the flag of
	// the iteration.
	init, done, byRef bool
	// native is the method of Generator a call resumes with, and via and
	// viaArgs what the generator showed before it.
	native, via uint8
	viaArgs     []value
	// argBase is the call's base on the argument stack.
	argBase int
	// og is the Generator object the instruction resumes, which the
	// record holds (an owner), but for an IterNext, whose iterator
	// register holds it; ex is the exception throw() throws in, owned
	// until it is.
	og, ex *object
	// caller is the instruction's frame.
	caller *vmFrame
	st     vmResumeState
	// base is the frame depth below the frames genPush pushed, and
	// throwing the exception being thrown when the resume began.
	base     int
	throwing *object
}

// The kinds of vmResume: the instruction that made it.
const (
	vmResumeIterInit uint8 = iota + 1
	vmResumeIterNext
	vmResumeMethod
)

// vmGenRun is a run's state for generators and Traversable iterations,
// allocated when the run first needs it.
type vmGenRun struct {
	// genErr is the error of a resume genCurrent made itself (a
	// ClosedGeneratorException thrown into a delegator), for genCur.
	genErr error
	// objIters are the run's iterations of Traversable objects: an
	// iterator register names its slot (vmObjIter).
	objIters     []vmObjIter
	freeObjIters []int
	// resumes are the instructions that resume generators, innermost
	// last, and records the record of each depth. pendThrow and pendExit
	// are the exception or the exit (plus one) the frame genEnter pushed
	// starts with.
	resumes, records []*vmResume
	pendThrow        *object
	pendExit         int
	// The first ones live here, so that a run with a generator allocates
	// once for all of this.
	objItersBuf [2]vmObjIter
	resumesBuf  [4]*vmResume
	recordsBuf  [4]*vmResume
	first       [2]vmResume
}

func (s *vmState) genRun() *vmGenRun {
	if s.gens == nil {
		gr := new(vmGenRun)
		gr.objIters = gr.objItersBuf[:0]
		gr.resumes = gr.resumesBuf[:0]
		gr.records = append(gr.recordsBuf[:0], &gr.first[0], &gr.first[1])
		s.gens = gr
	}
	return s.gens
}

// vmYielded is how the run of a generator's frame that yielded ends, for
// genResumeNext. It is never written.
var vmYielded completion

// errResumed is what an instruction returns once the frame of a generator
// it resumes is on the stack: the loop goes on in that frame.
var errResumed error = vmResumedError{start: true}

// errResumedOn and errResumedStopped report that a resume went on after
// its generator's frame left the stack (genYielded, genReturned): the
// loop goes on at the top frame's pc, or the run ended.
var (
	errResumedOn      error = vmResumedError{}
	errResumedStopped error = vmResumedError{stopped: true}
)

// vmResumedError is the type of errResumed, errResumedOn and
// errResumedStopped alone, so that isResumed is a comparison of the type
// word, not a call comparing two errors. The loop hands them to raise
// like an instruction's error, which keeps its own code as it was.
type vmResumedError struct{ start, stopped bool }

// genResumedOn is raise for a vmResumedError: the pushed frame starts
// (genStartPending), or the loop goes on, or the run ended.
func (s *vmState) genResumedOn(e vmResumedError) bool {
	switch {
	case e.start:
		return s.genStartPending()
	case e.stopped:
		return false
	}
	return true
}

func (vmResumedError) Error() string { return "a generator's frame was pushed" }

// isResumed reports errResumed.
func isResumed(err error) bool {
	_, ok := err.(vmResumedError)
	return ok
}

// genPlain reports a generator whose resume genResumeNext starts without a
// step of its own: it yields from no generator, has a frame, is not
// running and has no do-init flag.
func genPlain(g *vmGenerator) bool {
	return g.from == nil && g.frame != nil && !g.running && !g.doInit
}

// genNeedsInit reports a generator that zend_generator_ensure_initialized
// runs to its first yield.
func genNeedsInit(g *vmGenerator) bool {
	return g.value.kind == valueUndefined && g.frame != nil && g.from == nil
}

// genAcquire starts the record of the instruction of frame f, the top
// frame, that resumes generator object o, which the record now holds.
func (s *vmState) genAcquire(kind uint8, o *object, f *vmFrame) *vmResume {
	gr := s.genRun()
	d := len(gr.resumes)
	if d == len(gr.records) {
		gr.records = append(gr.records, new(vmResume))
	}
	r := gr.records[d]
	r.kind, r.og, r.caller = kind, o, f
	gr.resumes = append(gr.resumes, r)
	return r
}

// genRelease ends record r, the top one, which holds nothing any more.
func (s *vmState) genRelease(r *vmResume) {
	gr := s.gens
	if gr.resumes[len(gr.resumes)-1] != r {
		// Records end innermost first; anything else is a broken
		// invariant, which must not take another instruction's record.
		panic("runtime: a resume record ended out of order")
	}
	gr.resumes[len(gr.resumes)-1] = nil
	gr.resumes = gr.resumes[:len(gr.resumes)-1]
	*r = vmResume{}
}

// Outcomes of genLeft.
const (
	// vmResumeAgain: another generator's frame of the resume is on the
	// stack (genStartPending starts it).
	vmResumeAgain = iota
	// vmResumeDone: the resume is over; the instruction finishes.
	vmResumeDone
	// vmResumeFailed: the instruction fails with the error, and its
	// record is gone, with what it held released.
	vmResumeFailed
)

// genResumeIn resumes generator r.og for the instruction of record r, the
// top record, in this loop; init says it is the resume of
// zend_generator_ensure_initialized. It returns nil when the resume was
// over without a frame to run, errResumed when the generator's frame is on
// the stack, or the resume's error.
func (s *vmState) genResumeIn(r *vmResume, init bool) error {
	gr := s.gens
	if gr.resumes[len(gr.resumes)-1] != r {
		return s.internal("a resume that is not the innermost one")
	}
	r.init, r.done = init, false
	g := r.og.gen
	r.st = vmResumeState{og: g}
	run, err := s.genResumeNext(&r.st, nil)
	if err != nil {
		return err
	}
	if !run {
		if init {
			g.atFirst = true
		}
		return nil
	}
	fetched, err := s.genEnter(r)
	if err != nil {
		return err
	}
	if fetched {
		if init {
			r.og.gen.atFirst = true
		}
		return nil
	}
	return errResumed
}

// genEnter puts the frame of the generator that resume r runs next on the
// stack, at the instruction it goes on at, or with the exception or the
// exit it is to start with pending (genStartPending). It reports true when
// the frame did not run because the array or iterator the generator yields
// from gave the next element (genFetchDelegated).
func (s *vmState) genEnter(r *vmResume) (bool, error) {
	g, og := r.st.g, r.st.og
	if err := s.genEnterCheck(); err != nil {
		return false, err
	}
	s.nesting++
	r.throwing, s.throwing = s.throwing, nil
	r.base = s.genPush(g, og)
	gf := g.frame
	gf.resumed = true
	if fetched, err := s.genFetchDelegated(g); fetched || err != nil {
		s.genPop(g, nil, r.base, false)
		s.nesting--
		s.throwing = r.throwing
		return fetched, err
	}
	s.genResumeCalls(g, gf)
	switch {
	case g.throwIn != nil:
		ex := g.throwIn
		g.throwIn = nil
		if g.values.kind != valueUndefined {
			// A destructor can run here, and resume generators of its
			// own: the exception is pending only after it.
			v := g.values
			g.values = value{}
			_ = s.releaseValue(v)
		}
		s.gens.pendThrow = ex
	case g.exitIn != 0:
		s.gens.pendExit = g.exitIn
		g.exitIn = 0
	default:
		gf.pc++
	}
	return false, nil
}

// genStartPending throws the exception, or makes the exit, that the frame
// genEnter pushed starts with. It reports, like raise, whether the loop
// goes on at the top frame's pc.
func (s *vmState) genStartPending() bool {
	gr := s.gens
	if ex := gr.pendThrow; ex != nil {
		gr.pendThrow = nil
		return s.throwObject(ex)
	}
	if code := gr.pendExit; code != 0 {
		gr.pendExit = 0
		return s.exitFrames(code - 1)
	}
	return true
}

// genLeft goes on with the top resume after its generator's frame, the
// top frame, yielded (out nil: the frame is already off the stack),
// returned or was left by *out: the frame goes as runGenerator lets it
// go, and the resume takes its next step (genResumeNext). It reports what
// the loop does next; for vmResumeFailed the error is the instruction's.
func (s *vmState) genLeft(gf *vmFrame, out *completion) (int, error) {
	gr := s.gens
	r := gr.resumes[len(gr.resumes)-1]
	if r.st.g.frame != gf {
		return vmResumeFailed, s.internal("a generator's frame left without its resume")
	}
	if out == nil {
		s.genPop(r.st.g, nil, r.base, false)
		out = &vmYielded
	} else {
		s.genPop(r.st.g, out, r.base, releasesOn(out.kind))
	}
	s.nesting--
	s.throwing = r.throwing
	if out == &vmYielded && genYieldedOwn(r, gf) {
		// genResumeNext after a generator that the resume was made for
		// yielded a value of its own: the resume is over.
		r.done = true
		if r.init {
			r.og.gen.atFirst = true
		}
		return vmResumeDone, nil
	}
	run, err := s.genResumeNext(&r.st, out)
	fetched := false
	if err == nil && run {
		if fetched, err = s.genEnter(r); err == nil && !fetched {
			return vmResumeAgain, nil
		}
	}
	if err != nil {
		return vmResumeFailed, s.genResumeFailed(r, err)
	}
	r.done = true
	if r.init {
		r.og.gen.atFirst = true
	}
	return vmResumeDone, nil
}

// genYieldedOwn reports that generator frame gf of resume r, which just
// yielded, belongs to the generator the resume was made for and yielded a
// value of its own, not one of a yield from: genResumeNext would end the
// resume there.
func genYieldedOwn(r *vmResume, gf *vmFrame) bool {
	return r.st.g == r.st.og && gf.fn.code[gf.pc].op != bytecode.OpYieldFrom
}

// genYielded and genReturned go on with the top resume after generator
// frame gf, the top frame, yielded (it is already off the stack) or
// returned v (owned). genReturned reports, like raise, whether the loop
// goes on at the top frame's pc; genYielded returns errResumedOn or
// errResumedStopped for the loop to raise. They keep the resume's work out
// of the loop, whose dispatch the extra code would slow down.
//
// Each does what genLeft said: the instruction fails, another frame of
// the resume starts, or the instruction finishes (genFinish).
//
//go:noinline
func (s *vmState) genYielded(gf *vmFrame) error {
	gr := s.gens
	if r := gr.resumes[len(gr.resumes)-1]; r.kind == vmResumeMethod && r.phase == 2 {
		if g := r.st.g; g.frame == gf && g.from == nil && gr.genErr == nil && genYieldedOwn(r, gf) {
			// next, send or throw on a generator that yields from
			// nothing yielded: genLeft's resume is over, and the call
			// finishes as genCallResumed finishes it, without looking
			// the record and the result up again.
			s.genPop(g, nil, r.base, false)
			s.nesting--
			s.throwing = r.throwing
			if s.genMethodYielded(r, g) {
				return errResumedOn
			}
			return errResumedStopped
		}
	}
	ok := false
	switch act, err := s.genLeft(gf, nil); act {
	case vmResumeFailed:
		ok = s.raise(err)
	case vmResumeAgain:
		ok = s.genStartPending()
	default:
		ok = s.genFinish()
	}
	if ok {
		return errResumedOn
	}
	return errResumedStopped
}

// genMethodYielded is genFinish for record r of next, send or throw after
// generator g, which yields from nothing, yielded: the result is null for
// next and the value g yielded otherwise (genMethodResult), and the
// CallPending finishes (genCallDone).
func (s *vmState) genMethodYielded(r *vmResume, g *vmGenerator) bool {
	f := s.frames[len(s.frames)-1]
	n := len(s.calls)
	if f != r.caller || n == 0 || s.calls[n-1].depth != len(s.frames) {
		return s.raise(s.internal("a method of Generator finished without its pending call"))
	}
	pc := f.pc
	in := &f.fn.code[pc]
	out := nullValue()
	if r.native != genNext {
		out = genCopyOut(g.value)
	}
	if err := s.genCallDone(f, &s.calls[n-1], in, r, out); err != nil {
		if isResumed(err) {
			return s.genStartPending()
		}
		return s.raise(err)
	}
	if s.stopped() {
		return false
	}
	return s.genAdvance(f, in, pc+1)
}

//go:noinline
func (s *vmState) genReturned(gf *vmFrame, v value) bool {
	switch act, err := s.genLeftReturn(gf, v); act {
	case vmResumeFailed:
		return s.raise(err)
	case vmResumeAgain:
		return s.genStartPending()
	}
	return s.genFinish()
}

// genFinish finishes the instruction of the top frame, an IterInit, an
// IterNext or a CallPending whose resume is over, from where it stopped and
// without another step, as its case in the loop goes on: it reports, like
// raise, whether the loop goes on at the top frame's pc.
func (s *vmState) genFinish() bool {
	f := s.frames[len(s.frames)-1]
	pc := f.pc
	in := &f.fn.code[pc]
	if in.op == bytecode.OpCallPending {
		if err := s.genCallResumed(in); err != nil {
			if isResumed(err) {
				return s.genStartPending()
			}
			return s.raise(err)
		}
		if s.stopped() {
			return false
		}
		return s.genAdvance(f, in, pc+1)
	}
	more, err := s.iterResumed(f, in)
	if err != nil {
		if isResumed(err) {
			return s.genStartPending()
		}
		return s.raise(err)
	}
	if s.stopped() {
		return false
	}
	if more {
		return s.genAdvance(f, in, pc+1)
	}
	return s.genAdvance(f, in, int(in.c))
}

// genAdvance is the end of an instruction of frame f the loop finished for
// a resume: what it read and no later code reads is released, and the
// frame goes on at next, after a cancellation poll on a back-edge.
func (s *vmState) genAdvance(f *vmFrame, in *vmInstr, next int) bool {
	if in.nkill != 0 {
		if err := s.kill(f, in); err != nil {
			return s.raise(err)
		}
	}
	if next <= f.pc && s.poll() {
		return false
	}
	f.pc = next
	return true
}

// popLeaving is pop for the callers that can find a generator's frame an
// instruction resumed on top when a stop leaves the loop: the unwinding at
// the end of the run, a nested run's cleanup and genPop.
func (s *vmState) popLeaving(release bool) error {
	if s.frames[len(s.frames)-1].resumed {
		return s.genLeaveStopped(release)
	}
	return s.pop(release)
}

// genLeftReturn, genLeftThrow and genLeftExit are genLeft for a frame
// that returned v (owned), that exception ex (owned) left, or that an exit
// with status code left. The completion lives in their frames, not in the
// frames of the loop and the unwinding.
//
//go:noinline
func (s *vmState) genLeftReturn(gf *vmFrame, v value) (int, error) {
	c := completion{kind: endReturn, value: v, returnOwned: true}
	return s.genLeft(gf, &c)
}

//go:noinline
func (s *vmState) genLeftThrow(gf *vmFrame, ex *object) (int, error) {
	c := completion{kind: endThrow, err: &vmThrown{object: ex}}
	return s.genLeft(gf, &c)
}

//go:noinline
func (s *vmState) genLeftExit(gf *vmFrame, code int) (int, error) {
	c := completion{kind: endExit, code: code}
	return s.genLeft(gf, &c)
}

// genLeaveStopped is pop for a resumed generator's frame when a stop (a
// fatal error, a limit, the host) leaves it: the frame goes without going
// on with the resume, which ends with what it held released, as the
// nested run left the frame and the instruction then returned the stop.
func (s *vmState) genLeaveStopped(release bool) error {
	gr := s.gens
	r := gr.resumes[len(gr.resumes)-1]
	out := s.end
	if !s.ended {
		out = completion{kind: endInternal}
	}
	s.genPop(r.st.g, &out, r.base, release)
	s.nesting--
	s.throwing = r.throwing
	_ = s.genResumeFailed(r, out)
	return nil
}

// genTakeDone is the record of the instruction of frame f, whose resume
// is over and which the loop finishes (the resumeAct of loop); method says
// the instruction is a CallPending.
func (s *vmState) genTakeDone(f *vmFrame, method bool) (*vmResume, error) {
	if gr := s.gens; gr != nil && len(gr.resumes) > 0 {
		if r := gr.resumes[len(gr.resumes)-1]; r.done && r.caller == f && (r.kind == vmResumeMethod) == method {
			r.done = false
			return r, nil
		}
	}
	return nil, s.internal("an instruction finished without its resume being over")
}

// genResumeFailed ends record r, the top one, after the error err,
// releasing what it held in the order of the nested resume it replaces,
// and returns the error the instruction fails with.
func (s *vmState) genResumeFailed(r *vmResume, err error) error {
	kind, native, via, viaArgs, og, ex := r.kind, r.native, r.via, r.viaArgs, r.og, r.ex
	if t, ok := err.(*Throwable); ok && kind == vmResumeMethod {
		// An error of the method itself: its frame is the top one of the
		// trace (zend_throw_error in an internal function).
		err = &vmInternalFrameThrow{function: "Generator->" + genNames[native-genRewind], args: append([]value(nil), s.args[r.argBase:]...), thrown: t}
	}
	s.genRelease(r)
	if kind == vmResumeMethod {
		if ex != nil {
			_ = s.releaseObject(ex)
		}
		og.gen.via, og.gen.viaArgs = via, viaArgs
	}
	if kind != vmResumeIterNext {
		_ = s.releaseObject(og)
	}
	return err
}

// thrownOf is the exception completion c ends with, or nil.
func (s *vmState) thrownOf(c completion) *object {
	var t *vmThrown
	if c.kind == endThrow && errors.As(c.err, &t) {
		return t.object
	}
	return nil
}

// genFold combines err, raised while a finished generator's frame was
// released, with out, how it finished.
func (s *vmState) genFold(out completion, err error) completion {
	next, ok, fail := s.thrownObject(err)
	if !ok {
		var c completion
		if errors.As(fail, &c) {
			return c
		}
		return s.x.fail(endInternal, fail)
	}
	if prev := s.thrownOf(out); prev != nil {
		s.setPrevious(next, prev)
	}
	return completion{kind: endThrow, err: &vmThrown{object: next}}
}

// yield is ZEND_YIELD in generator frame f: the value and key replace the
// ones the generator yielded before, and the frame suspends.
func (s *vmState) yield(f *vmFrame, in *vmInstr) error {
	o := f.generator
	if o == nil || o.gen == nil {
		return s.internal("yield outside a generator's frame")
	}
	g := o.gen
	if g.forced {
		return &Throwable{"Error", "Cannot yield from finally in a force-closed generator"}
	}
	flags := in.aux
	var v value
	switch {
	case flags&uint16(bytecode.YieldValue) == 0:
		v = nullValue()
	case flags&uint16(bytecode.YieldNotice) != 0:
		s.h.warn(levelNotice, "Only variable references should be yielded by reference")
		if s.stopped() {
			return nil
		}
		v = f.regs[in.b].deref()
		retain(v)
	case flags&uint16(bytecode.YieldRef) != 0:
		v = f.regs[in.b]
		retain(v)
	default:
		v = f.regs[in.b].deref()
		retain(v)
	}
	var k value
	if flags&uint16(bytecode.YieldKey) != 0 {
		k = f.regs[in.c].deref()
		retain(k)
		if k.kind == valueInt && k.integer > g.largest {
			g.largest = k.integer
		}
	} else {
		// largest_used_integer_key++ wraps around like a zend_long.
		g.largest++
		if s.prog.width == 32 {
			g.largest = int64(int32(g.largest))
		}
		k = s.h.number(g.largest)
	}
	oldV, oldK := g.value, g.key
	g.value, g.key = v, k
	err := s.releaseValue(oldV)
	err = s.chainErrors(err, s.releaseValue(oldK))
	g.send = in.a + 1
	err = s.chainErrors(err, s.setReg(f.regs, in.a, nullValue()))
	return err
}

// yieldFrom is ZEND_YIELD_FROM in generator frame f. It reports whether
// the frame suspends: an array or an iterator is walked by the resumes
// from now on, a generator becomes the delegate; a delegate that already
// returned gives its return value at once.
func (s *vmState) yieldFrom(f *vmFrame, in *vmInstr) (bool, error) {
	o := f.generator
	if o == nil || o.gen == nil {
		return false, s.internal("yield from outside a generator's frame")
	}
	g := o.gen
	if g.forced {
		return false, &Throwable{"Error", "Cannot use \"yield from\" in a force-closed generator"}
	}
	v := f.regs[in.b].deref()
	switch {
	case v.kind == valueArray:
		retain(v)
		g.values, g.pos = v, 0
	case v.kind == valueObject && v.object.gen != nil:
		inner := v.object.gen
		if inner.frame == nil {
			return false, &Throwable{"Error", "Generator passed to yield from was aborted without proper return and is unable to continue"}
		}
		if inner.hasRet {
			retain(inner.retval)
			err := s.setReg(f.regs, in.a, inner.retval)
			return false, s.chainErrors(err, s.releaseValue(inner.retval))
		}
		if s.genCurrent(inner) == g {
			return false, &Throwable{"Error", "Impossible to yield from the Generator being currently run"}
		}
		v.object.refcount++
		g.from = v.object
		g.doInit = true
	case v.kind == valueObject && s.isTraversable(v.object):
		it, err := s.objectIterator(v.object, false)
		if err != nil {
			return false, err
		}
		if err := s.iterRewind(it.object); err != nil {
			_ = s.releaseValue(it)
			return false, err
		}
		g.values, g.pos = it, 0
	default:
		return false, &Throwable{"Error", "Can use \"yield from\" only with arrays and Traversables"}
	}
	g.send = 0
	return true, s.setReg(f.regs, in.a, nullValue())
}

// genNextDelegated is zend_generator_get_next_delegated_value: the next
// element of the array or the iterator g yields from becomes its value
// and key. It reports false when the walk is over, and g goes on after
// its yield from.
func (s *vmState) genNextDelegated(g *vmGenerator) (bool, error) {
	if g.values.kind == valueArray {
		a := g.values.array
		pos, b, stopped := nextLive(a, int(g.pos), s.poll)
		if stopped {
			return false, nil
		}
		if b == nil {
			_ = s.releaseValue(g.values)
			g.values = value{}
			return false, nil
		}
		g.pos = int64(pos)
		v := b.val.deref()
		retain(v)
		var k value
		if b.key.isString {
			k = stringValue(b.key.text)
		} else {
			k = s.h.number(b.key.integer)
		}
		oldV, oldK := g.value, g.key
		g.value, g.key = v, k
		return true, s.chainErrors(s.releaseValue(oldV), s.releaseValue(oldK))
	}
	more, v, k, err := s.objectIterStep(&g.values, &g.pos, true, true)
	if err != nil || !more {
		_ = s.releaseValue(g.values)
		g.values = value{}
		return false, err
	}
	oldV, oldK := g.value, g.key
	g.value, g.key = v, k
	return true, s.chainErrors(s.releaseValue(oldV), s.releaseValue(oldK))
}

// destroyGenerator is zend_generator_dtor_storage: a generator that is
// suspended inside a try with a finally block runs that finally block,
// and the ones around it, before its frame is freed; a yield there throws.
func (s *vmState) destroyGenerator(o *object) error {
	g := o.gen
	if g.values.kind != valueUndefined {
		v := g.values
		g.values = value{}
		if err := s.releaseValue(v); err != nil {
			return err
		}
	}
	if from := g.from; from != nil {
		g.from = nil
		if err := s.releaseObject(from); err != nil {
			return err
		}
	}
	gf := g.frame
	if gf == nil {
		return nil
	}
	if gf.fn.finallyAt == nil || gf.pc >= len(gf.fn.finallyAt) || gf.fn.finallyAt[gf.pc] < 0 || g.running {
		return s.closeGenerator(g)
	}
	h := gf.fn.handlers[gf.fn.finallyAt[gf.pc]]
	g.forced = true
	saved := s.throwing
	s.throwing = nil
	out := s.runGeneratorFinally(g, int(h.target))
	s.throwing = saved
	if g.frame != nil {
		if err := s.closeGenerator(g); err != nil && out.kind == endNormal {
			return err
		}
	}
	if out.kind != endNormal && out.kind != endReturn {
		return out
	}
	return nil
}

// runGeneratorFinally resumes g at target, the finally block around its
// suspension point, with nothing pending: the block and those around it
// run, and the generator ends at the last one.
func (s *vmState) runGeneratorFinally(g *vmGenerator, target int) completion {
	gf := g.frame
	// The temporaries the finally block does not use go first
	// (zend_generator_cleanup_unfinished_execution up to the finally op).
	var live []uint32
	if hi := gf.fn.finallyAt[gf.pc]; hi >= 0 {
		live = gf.fn.handlers[hi].live
	}
	var first error
	s.genReleaseUnfinished(g, gf, live, func(err error) { first = s.keepError(first, err) })
	// An exception a destructor threw there waits while the finally block
	// runs, and comes back after it: as the current exception, or as the
	// previous of one the block threw (zend_generator_dtor_storage).
	var saved *object
	if first != nil {
		ex, ok, fail := s.thrownObject(first)
		if !ok {
			var c completion
			if errors.As(fail, &c) {
				return c
			}
			return s.x.fail(endInternal, fail)
		}
		saved = ex
	}
	gf.pend = append(gf.pend[:0], vmPending{h: gf.fn.finallyAt[gf.pc], kind: pendClose})
	gf.pc = target - 1
	out, _, err := s.runGenerator(g, g)
	if err != nil {
		// g's values were released first, so nothing was fetched: no
		// error comes before the frame runs.
		out = s.x.fail(endInternal, err)
	}
	if saved != nil {
		switch next := s.thrownOf(out); {
		case next != nil:
			s.setPrevious(next, saved)
		case out.kind == endNormal || out.kind == endReturn:
			out = completion{kind: endThrow, err: &vmThrown{object: saved}}
		default:
			_ = s.releaseObject(saved)
		}
	}
	return out
}

// genReleaseUnfinished frees the unfinished execution of gf, g's suspended
// frame: the calls it is building innermost first and then the
// temporaries that live does not keep, in the unwinding's order. The frame
// stands on the stack meanwhile, marked as left, so a destructor that runs
// there has the frame below it as its caller, as PHP frees these in the
// caller's context (zend_generator_cleanup_unfinished_execution).
func (s *vmState) genReleaseUnfinished(g *vmGenerator, gf *vmFrame, live []uint32, keep func(error)) {
	via, leaving := gf.via, gf.leaving
	gf.via, gf.leaving = 0, true
	s.frames = append(s.frames, gf)
	s.genResumeCalls(g, gf)
	s.releaseUnwound(gf, live, live == nil, keep)
	s.releaseArgs(gf, keep)
	s.frames = s.frames[:len(s.frames)-1]
	gf.via, gf.leaving = via, leaving
}

// closeGenerator is zend_generator_close for a generator that did not
// finish: its variables, its object, its extra arguments and then the
// temporaries of the code it is suspended in are freed.
func (s *vmState) closeGenerator(g *vmGenerator) error {
	gf := g.frame
	if gf == nil {
		return nil
	}
	g.frame = nil
	var first error
	keep := func(err error) { first = s.keepError(first, err) }
	for i := range gf.locals {
		v := gf.locals[i]
		gf.locals[i] = value{}
		keep(s.releaseValue(v))
	}
	if gf.call != nil {
		keep(s.releaseValue(gf.call.named))
		gf.call = nil
	}
	if this := gf.this; this != nil {
		gf.this = nil
		keep(s.releaseObject(this))
	}
	for i, v := range gf.extra {
		gf.extra[i] = value{}
		keep(s.releaseValue(v))
	}
	gf.extra = nil
	// The unfinished execution goes last, in the unwinding's order: its
	// calls, innermost first, then its temporaries
	// (zend_generator_cleanup_unfinished_execution).
	s.genReleaseUnfinished(g, gf, nil, keep)
	clear(gf.regs)
	s.dropPending(gf, true)
	if c := gf.closure; c != nil {
		gf.closure = nil
		keep(s.releaseObject(c))
	}
	return first
}

// freeGeneratorStorage releases what a Generator object holds when it is
// freed (zend_generator_free_storage): the frame, if it is still there,
// then the value, the key and the return value.
func (h *heap) freeGeneratorStorage(o *object, dead map[gcNode]bool) error {
	g := o.gen
	if g == nil {
		return nil
	}
	o.gen = nil
	var first error
	rel := func(v value) {
		first = h.mergeObjectErrors(first, h.releaseOutside(v, dead))
	}
	if gf := g.frame; gf != nil {
		g.frame = nil
		for _, vs := range [...][]value{gf.locals, gf.extra, gf.regs} {
			for i, v := range vs {
				vs[i] = value{}
				rel(v)
			}
		}
		for _, p := range gf.pend {
			rel(p.val)
			if p.ex != nil {
				rel(value{kind: valueObject, object: p.ex})
			}
		}
		if gf.this != nil {
			rel(value{kind: valueObject, object: gf.this})
		}
		if gf.closure != nil {
			rel(value{kind: valueObject, object: gf.closure})
		}
	}
	genReleaseCalls(g, rel)
	if g.from != nil {
		rel(value{kind: valueObject, object: g.from})
	}
	if g.throwIn != nil {
		rel(value{kind: valueObject, object: g.throwIn})
	}
	rel(g.values)
	rel(g.value)
	rel(g.key)
	if g.hasRet {
		rel(g.retval)
	}
	return first
}

// generatorEdges visits what a Generator object keeps alive
// (zend_generator_get_gc).
func generatorEdges(g *vmGenerator, cell func(value)) {
	if gf := g.frame; gf != nil {
		for _, vs := range [...][]value{gf.regs, gf.locals, gf.extra} {
			for _, v := range vs {
				cell(v)
			}
		}
		for _, p := range gf.pend {
			cell(p.val)
			if p.ex != nil {
				cell(value{kind: valueObject, object: p.ex})
			}
		}
		if gf.this != nil {
			cell(value{kind: valueObject, object: gf.this})
		}
		if gf.closure != nil {
			cell(value{kind: valueObject, object: gf.closure})
		}
	}
	for _, v := range g.args {
		cell(v)
	}
	for _, c := range g.calls {
		cell(c.named)
		if c.this != nil {
			cell(value{kind: valueObject, object: c.this})
		}
		if c.closure != nil {
			cell(value{kind: valueObject, object: c.closure})
		}
	}
	if g.from != nil {
		cell(value{kind: valueObject, object: g.from})
	}
	cell(g.values)
	cell(g.value)
	cell(g.key)
	if g.hasRet {
		cell(g.retval)
	}
}

// callGenerator runs the method of Generator the pending call names. The
// call stays on the argument stack while the generator runs, so the
// arguments show in a backtrace as those of the method's frame. A resume
// the method makes runs in this loop (genResumeIn), and the call finishes
// when the resume is over (genCallResumed).
func (s *vmState) callGenerator(rec *vmPendingCall, in *vmInstr) error {
	f := s.frames[len(s.frames)-1]
	o := rec.this
	if o == nil || o.gen == nil {
		return s.internal("a method of Generator called on another object")
	}
	name := genNames[rec.native-genRewind]
	args := s.args[rec.base:]
	for i := range args {
		if args[i].kind == valueReference {
			t := args[i].ref.target
			retain(t)
			old := args[i]
			args[i] = t
			if err := s.releaseValue(old); err != nil {
				return err
			}
		}
	}
	want := 0
	if rec.native == genSend || rec.native == genThrow {
		want = 1
	}
	if rec.named.kind == valueArray {
		pos := 0
		for b, ok := rec.named.array.next(&pos); ok; b, ok = rec.named.array.next(&pos) {
			pname := "value"
			if rec.native == genThrow {
				pname = "exception"
			}
			if want == 0 || b.key.text != pname {
				return &Throwable{"Error", "Unknown named parameter $" + b.key.text}
			}
			if len(args) > 0 {
				return &Throwable{"Error", "Named parameter $" + b.key.text + " overwrites previous argument"}
			}
			v := b.val.deref()
			retain(v)
			s.args = append(s.args, v)
		}
		named := rec.named
		rec.named = value{}
		if err := s.releaseValue(named); err != nil {
			return err
		}
		args = s.args[rec.base:]
	}
	if len(args) != want {
		plural := "s"
		if want == 1 {
			plural = ""
		}
		return &vmInternalFrameThrow{function: "Generator->" + name, args: append([]value(nil), args...),
			thrown: &Throwable{"ArgumentCountError", "Generator::" + name + "() expects exactly " + strconv.Itoa(want) + " argument" + plural + ", " + strconv.Itoa(len(args)) + " given"}}
	}
	if rec.native == genThrow && (args[0].kind != valueObject || !isThrowableClass(args[0].object.class)) {
		return &vmInternalFrameThrow{function: "Generator->throw", args: append([]value(nil), args...),
			thrown: &Throwable{"TypeError", "Generator::throw(): Argument #1 ($exception) must be of type Throwable, " + valueName(args[0]) + " given"}}
	}
	o.refcount++
	g := o.gen
	r := s.genAcquire(vmResumeMethod, o, f)
	r.native, r.via, r.viaArgs, r.argBase = rec.native, g.via, g.viaArgs, rec.base
	g.via, g.viaArgs = rec.native, args
	if rec.native == genThrow {
		r.ex = args[0].object
		r.ex.refcount++
	}
	out, err := s.genMethod(r, s.args[r.argBase:])
	if err != nil {
		return s.genCallFailed(r, out, err)
	}
	return s.genCallDone(f, rec, in, r, out)
}

// genCallResumed finishes the CallPending of a method of Generator once
// its resume is over. The call is still the innermost pending one: it
// stayed on the stack while the generator ran. After the resume of next,
// send and throw only the result is left to compute (genMethod's phase
// 2), which is done here; the methods that only made sure the generator
// started go on in genMethod.
func (s *vmState) genCallResumed(in *vmInstr) error {
	f := s.frames[len(s.frames)-1]
	r, err := s.genTakeDone(f, true)
	if err != nil {
		return err
	}
	n := len(s.calls)
	if n == 0 || s.calls[n-1].depth != len(s.frames) {
		return s.internal("a method of Generator finished without its pending call")
	}
	rec := &s.calls[n-1]
	if r.phase != 2 {
		return s.genCall(f, rec, in, r)
	}
	out, err := s.genMethodResult(r)
	if err != nil {
		return s.genResumeFailed(r, err)
	}
	return s.genCallDone(f, rec, in, r, out)
}

// genCall goes on with the method of resume r from where r.phase says it
// got, and finishes the call (genCallDone).
func (s *vmState) genCall(f *vmFrame, rec *vmPendingCall, in *vmInstr, r *vmResume) error {
	out, err := s.genMethod(r, s.args[r.argBase:])
	if err != nil {
		return s.genCallFailed(r, out, err)
	}
	return s.genCallDone(f, rec, in, r, out)
}

// genCallFailed is the error err of the method of resume r: errResumed
// leaves the call to its resume, any other error ends it.
func (s *vmState) genCallFailed(r *vmResume, out value, err error) error {
	if isResumed(err) {
		return err
	}
	if out.kind >= valueArray {
		_ = s.releaseValue(out)
	}
	return s.genResumeFailed(r, err)
}

// genCallDone finishes the call of resume r's method with its result out
// (owned): the result goes to the destination register and what the call
// held is released.
func (s *vmState) genCallDone(f *vmFrame, rec *vmPendingCall, in *vmInstr, r *vmResume, out value) error {
	o := r.og
	o.gen.via, o.gen.viaArgs = r.via, r.viaArgs
	s.genRelease(r)
	if s.stopped() {
		_ = s.releaseObject(o)
		return nil
	}
	err := s.dropArgs(len(s.args) - rec.base)
	if perr := s.popCall(); err == nil {
		err = perr
	}
	if serr := s.setReg(f.regs, in.a, out); err == nil {
		err = serr
	}
	if out.kind >= valueArray {
		if rerr := s.releaseValue(out); err == nil {
			err = rerr
		}
	}
	_ = s.releaseObject(o)
	return err
}

// genCopyOut is an owned copy of a value a generator holds, as the methods
// of Generator return it: the value of a reference, and null for nothing.
func genCopyOut(v value) value {
	v = v.deref()
	if v.kind == valueUndefined {
		return nullValue()
	}
	retain(v)
	return v
}

// genMethod is the method r.native of generator r.og with the arguments
// args, from where r.phase says it got: 0 before anything, 1 after
// zend_generator_ensure_initialized, 2 after the resume of next, send and
// throw. The result is owned. errResumed says a resume put the
// generator's frame on the stack: the method goes on from r, which the
// resume keeps, once it is over.
func (s *vmState) genMethod(r *vmResume, args []value) (value, error) {
	o := r.og
	g := o.gen
	if r.phase == 0 && r.native != genDebugInfo {
		r.phase = 1
		if genNeedsInit(g) {
			if err := s.genResumeIn(r, true); err != nil {
				return value{}, err
			}
		}
	}
	switch r.native {
	case genRewind:
		if !g.atFirst {
			return value{}, &Throwable{"Exception", "Cannot rewind a generator that was already run"}
		}
		return nullValue(), nil
	case genValid:
		if _, err := s.genCur(g); err != nil {
			return value{}, err
		}
		return boolValue(g.frame != nil), nil
	case genCurrent, genKey:
		root, err := s.genCur(g)
		if err != nil {
			return value{}, err
		}
		if g.frame == nil {
			return nullValue(), nil
		}
		if r.native == genCurrent {
			return genCopyOut(root.value), nil
		}
		return genCopyOut(root.key), nil
	case genNext, genSend, genThrow:
		return s.genMethodResume(r, args)
	case genGetReturn:
		if !g.hasRet {
			return value{}, &Throwable{"Exception", "Cannot get return value of a generator that hasn't returned"}
		}
		return genCopyOut(g.retval), nil
	case genDebugInfo:
		return s.genDebugInfo(g)
	}
	return value{}, s.internal("unknown method %d of Generator", r.native)
}

// genMethodResume is next, send and throw from phase 1, after
// zend_generator_ensure_initialized: send puts the value into the yield
// it resumes, throw makes the exception the one the generator resumes
// with, and the generator is resumed (phase 2).
func (s *vmState) genMethodResume(r *vmResume, args []value) (value, error) {
	if r.phase == 1 {
		g := r.og.gen
		switch r.native {
		case genSend:
			if g.frame == nil {
				return nullValue(), nil
			}
			root, err := s.genCur(g)
			if err != nil {
				return value{}, err
			}
			if root.send != 0 && !root.running && root.frame != nil {
				v := args[0].deref()
				retain(v)
				err := s.setReg(root.frame.regs, root.send-1, v)
				_ = s.releaseValue(v)
				if err != nil {
					return value{}, err
				}
			}
		case genThrow:
			ex := r.ex
			if g.frame == nil {
				// A closed generator throws the exception in the caller.
				r.ex = nil
				return value{}, &vmThrown{object: ex}
			}
			root, err := s.genCur(g)
			if err != nil {
				return value{}, err
			}
			if root.running {
				return value{}, &Throwable{"Error", "Cannot resume an already running generator"}
			}
			if root.throwIn != nil {
				_ = s.releaseObject(root.throwIn)
			}
			root.throwIn, r.ex = ex, nil
		}
		r.phase = 2
		if err := s.genResumeIn(r, false); err != nil {
			return value{}, err
		}
	}
	return s.genMethodResult(r)
}

// genMethodResult is the result of next, send or throw after the resume:
// null for next, otherwise what the generator yielded, null once it ended.
func (s *vmState) genMethodResult(r *vmResume) (value, error) {
	if r.native == genNext {
		return nullValue(), nil
	}
	g := r.og.gen
	root, err := s.genCur(g)
	if err != nil {
		return value{}, err
	}
	if g.frame == nil {
		return nullValue(), nil
	}
	return genCopyOut(root.value), nil
}

// genDebugInfo is Generator::__debugInfo.
func (s *vmState) genDebugInfo(g *vmGenerator) (value, error) {
	arr := s.h.newArrayValue()
	name := g.fn.name
	if gf := g.frame; gf != nil && gf.scope != nil {
		name = gf.scope.name + "::" + name
	}
	if err := s.h.setElement(&arr, stringValue("function"), stringValue(name)); err != nil {
		return value{}, err
	}
	return arr, nil
}

// genRewind is zend_generator_rewind.
func (s *vmState) genRewind(o *object) error {
	if err := s.genEnsureInit(o); err != nil {
		return err
	}
	if !o.gen.atFirst {
		return &Throwable{"Exception", "Cannot rewind a generator that was already run"}
	}
	return nil
}
