package runtime

import (
	"context"
	"fmt"
	"testing"
)

// Calls of leaf methods and reads of a declared property of an object in a
// variable in the fast chain (W-17 stage 9B, batch six; REQ-001, REQ-025,
// REQ-026): $o->m($i) where the method's body is a leaf that may read and
// write declared properties of $this (fastCallMethod), and $o->p
// (fPropGet).

// methodLoop is the method workload's loop, short enough to run under
// every step limit.
const methodLoop = `<?php class Counter { public $n = 0; private $step;
  function __construct($step) { $this->step = $step; }
  function add($x) { $this->n = $this->n + $x * $this->step; return $this->n; } }
function run() { $c = new Counter(2); $s = 0; for ($i = 0; $i < 120; $i++) { $c->add($i); $s = ($s + $c->n) % 1000003; } return $s; } echo run();`

// leafMethodPrograms call leaf methods and read properties from loops with
// objects, properties and values the leaf takes and ones it must leave to
// the plain call.
var leafMethodPrograms = []struct{ name, src string }{
	// Getters, setters and accumulators with public, protected and private
	// properties; an inherited method on a subclass object; two classes
	// alternating at one call site; a method overridden with another body;
	// writes the body holds back when a later operation refuses (overflow,
	// division by zero); two writes to one property; typed properties.
	{"methodcalls", `<?php class P { public $n = 0; protected $k = 3; private $z = 0;
  function add($x) { $this->n = $this->n + $x * $this->k; return $this->n; }
  function get($x) { return $this->n + $x; }
  function set($x) { $this->n = $x; return $x; }
  function big($x) { $this->n = $this->n + $x; return $this->n * 4000000000000000000; }
  function div($x) { $this->n = $this->n + 1; return $x % $this->z; }
  function inc($x) { $this->n += $x; return $this->n; }
  function twice($x) { $this->n = $x; $this->n = $this->n + 1; return $this->n; } }
class Q extends P { }
class R extends P { function get($x) { return $this->n - $x + 1; } }
class R3 extends P { function get($x) { return $this->n - $x; } }
class T { public int $i = 0; public float $f = 0.5; public ?int $o = null;
  function seti($x) { $this->i = $x; return $this->i; }
  function setf($x) { $this->f = $x; return $this->f; }
  function seto($x) { $this->o = $x + 1; return $this->o; } }
function run() {
  $p = new P; $q = new Q; $r = new R; $s = 0;
  for ($i = 0; $i < 30; $i++) { $p->add($i); $s = $s + $p->n; $q->add($i); $s = $s + $q->get($i); } echo $s, " ", $p->n, " ", $q->n, "\n";
  $objs = [$p, $q, $r];
  for ($i = 0; $i < 12; $i++) { $o = $objs[$i % 3]; $s = $s + $o->get($i); $s = $s - $o->n; } echo $s, "\n";
  $o = $p; $r3 = new R3; for ($i = 0; $i < 8; $i++) { if ($i == 3) { $o = $r3; } if ($i == 6) { $o = $r; } $s = $s + $o->get($i); } echo $s, "\n";
  for ($i = 0; $i < 5; $i++) { $p->set($i); $s = $s + $p->n; } echo $s, " ", $p->n, "\n";
  try { for ($i = 0; $i < 5; $i++) { $r2 = $p->big($i); } } catch (Error $e) { echo "E"; } echo $r2, " ", $p->n, "\n";
  try { for ($i = 0; $i < 3; $i++) { $r2 = $p->div($i); } } catch (DivisionByZeroError $e) { echo "DBZ:", $e->getMessage(), " ", $p->n, "\n"; }
  for ($i = 0; $i < 4; $i++) { $r2 = $p->inc($i); } echo $r2, " ", $p->n, "\n";
  for ($i = 0; $i < 4; $i++) { $r2 = $p->twice($i); } echo $r2, " ", $p->n, "\n";
  $t = new T; $v = 7;
  for ($i = 0; $i < 3; $i++) { $r2 = $t->seti($i); } echo $r2, "\n";
  for ($i = 0; $i < 3; $i++) { $r2 = $t->setf($i); } echo $r2, $r2 === 2.0 ? "F" : "I", $t->f === 2.0 ? "F" : "I", "\n";
  $fl = 2.5; try { for ($i = 0; $i < 3; $i++) { $r2 = $t->seti($fl); } } catch (TypeError $e) { echo "TE\n"; } echo $t->i, $t->i === 2 ? "I" : "?", "\n";
  for ($i = 0; $i < 3; $i++) { $r2 = $t->seto($i); } echo $r2, "\n";
}
run();`},
	// Objects, properties and arguments the leaf leaves to the plain call:
	// properties holding arrays, objects, strings and null; a readonly
	// property; an uninitialized typed property; a property held by
	// reference; a variable holding a reference to the object, null or an
	// integer; a private method called from outside; __call; a static
	// method called on an instance; an undefined argument.
	{"methodrefused", `<?php class D { function __destruct() { echo "~"; } }
class M { public $n = 0; public $a = [1]; public $o; public $s = "5"; public readonly int $ro; public int $un;
  function add($x) { $this->n = $this->n + $x; return $this->n; }
  function arr($x) { return $x < $this->a; }
  function obj($x) { $this->o = $x; return $x; }
  function str($x) { return $this->s + $x; }
  function geta($x) { $x < 1; return $this->a; }
  function getun($x) { $x < 1; return $this->un; }
  function getn($x) { $x < 1; return $this->n; }
  function ro($x) { $this->ro = $x; return $x; }
  function un($x) { return $this->un + $x; }
  private function hid($x) { return $x + 1; }
  function __call($m, $args) { return 99; }
  static function st($x) { return $x + 2; } }
function run() {
  $m = new M; $m->o = new D;
  for ($i = 0; $i < 3; $i++) { $r = $m->arr($i); } echo $r ? "T" : "F", "\n";
  for ($i = 0; $i < 3; $i++) { $r = $m->geta($i); } $r[] = 2; echo isset($r[1]) ? "Y" : "N", isset($m->a[1]) ? "Y" : "N", "\n";
  $g = new M; $g->n = 5; $t = 0; for ($i = 0; $i < 4; $i++) { if ($i == 2) { unset($g->n); } $r = $g->getn($i); $t = $t + $r; } echo $t, "\n";
  try { for ($i = 0; $i < 3; $i++) { $r = $m->getun($i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  for ($i = 0; $i < 3; $i++) { $r = $m->obj($i); } echo "o", $m->o, "\n";
  for ($i = 0; $i < 3; $i++) { $r = $m->str($i); } echo $r, "\n";
  try { for ($i = 0; $i < 3; $i++) { $r = $m->ro($i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  try { for ($i = 0; $i < 3; $i++) { $r = $m->un($i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  $ref = &$m->n; for ($i = 0; $i < 3; $i++) { $m->add($i); } echo $m->n, $ref, "\n"; unset($ref);
  $mm = $m; $rm = &$mm; for ($i = 0; $i < 3; $i++) { $mm->add($i); } echo $m->n, "\n"; unset($rm);
  for ($i = 0; $i < 3; $i++) { $r = $m->hid($i); } echo $r, "\n";
  for ($i = 0; $i < 3; $i++) { $r = $m->nothere($i); } echo $r, "\n";
  for ($i = 0; $i < 3; $i++) { $r = $m->st($i); } echo $r, "\n";
  for ($i = 0; $i < 2; $i++) { $r = $m->add($u); } echo $r, "\n";
  $s = "x"; try { for ($i = 0; $i < 2; $i++) { $r = $m->add($s); } } catch (TypeError $e) { echo $e->getMessage(), "\n"; }
  $n = null; try { for ($i = 0; $i < 2; $i++) { $r = $n->add($i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  $k = 5; try { for ($i = 0; $i < 2; $i++) { $r = $k->add($i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
}
run();`},
	// Reads of properties of an object in a variable: public, private from
	// outside (an Error), a property of a subclass object, __get on an
	// undeclared one, a dynamic property and one unset; and the object's
	// destructor when its variable is overwritten in the loop.
	{"propget", `<?php class A { public $v = 1; private $h = 2; public $w;
  function __get($n) { return 40; } }
class B extends A { }
class W { public $v = 3; function bump($x) { $this->v = $this->v + $x; return $this->v; } function __destruct() { echo "~", $this->v; } }
function run() {
  $a = new A; $b = new B; $s = 0;
  for ($i = 0; $i < 10; $i++) { $s = $s + $a->v; $s = $s + $b->v; } echo $s, "\n";
  try { for ($i = 0; $i < 3; $i++) { $s = $s + $a->h; } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  for ($i = 0; $i < 3; $i++) { $s = $s + $a->nope; } echo $s, "\n";
  $a->dyn = 5; for ($i = 0; $i < 3; $i++) { $s = $s + $a->dyn; } echo $s, "\n";
  unset($a->v); for ($i = 0; $i < 3; $i++) { $s = $s + $a->v; } echo $s, "\n";
  $a->w = [1]; try { for ($i = 0; $i < 2; $i++) { $s = $s + $a->w; } } catch (TypeError $e) { echo "TE\n"; }
  for ($i = 0; $i < 4; $i++) { $w = new W; $w->bump($i); $s = $s + $w->v; } echo "|", $s, "\n";
}
run();`},
}

// TestVMLeafMethodShapes checks which methods leafOf takes.
func TestVMLeafMethodShapes(t *testing.T) {
	want := map[string]bool{"add": true, "get": true, "set": true, "big": true, "div": true, "twice": true,
		"seti": true, "setf": true, "seto": true}
	p := phpProgramWidth(t, leafMethodPrograms[0].src, 64)
	for i := range p.funcs {
		f := &p.funcs[i]
		if f.name == "run" || f.name == "{main}" || i >= len(p.leaves) {
			continue
		}
		if leaf := p.leaves[i] != nil && p.leaves[i].method; leaf != want[f.name] {
			t.Errorf("%s: method leaf %v, want %v", f.name, leaf, want[f.name])
		}
	}
	// A static method, a magic one, a private one and the constructor are
	// not method leaves; nor is a plain function with the same body.
	o := phpProgramWidth(t, leafMethodPrograms[1].src+` function plain($x) { return $x + 1; }`, 64)
	for i := range o.funcs {
		f := &o.funcs[i]
		if i >= len(o.leaves) {
			continue
		}
		switch f.name {
		case "st", "__call", "plain":
			if lf := o.leaves[i]; lf != nil && lf.method {
				t.Errorf("%s is a method leaf", f.name)
			}
		}
	}
}

// TestVMLeafMethodTaken checks that the method loop makes every call but
// the first (which fills the InitMethod's cache) through fCall.
func TestVMLeafMethodTaken(t *testing.T) {
	declined := 0
	leafDeclined = func() { declined++ }
	defer func() { leafDeclined = nil }()
	p := phpProgramWidth(t, methodLoop, 64)
	if leafCalls(p) != 1 {
		t.Fatalf("%d fCalls", leafCalls(p))
	}
	props := 0
	for i := range p.funcs {
		for j := range p.funcs[i].fast {
			if p.funcs[i].fast[j].code == fPropGet {
				props++
			}
		}
	}
	if props != 1 {
		t.Fatalf("%d fPropGets", props)
	}
	r := p.Run(vmConfig(t, 64))
	if r.Err != nil || declined != 1 {
		t.Fatalf("%v, %d declined", r.Err, declined)
	}
	if plain := unquickened(p).Run(vmConfig(t, 64)); plain.Steps != r.Steps || string(plain.Output) != string(r.Output) {
		t.Fatalf("plain %d %q, quick %d %q", plain.Steps, plain.Output, r.Steps, r.Output)
	}
}

// TestVMLeafMethodsMatchPlain runs the method programs three ways under
// every step limit (sampled for the long ones), every frames limit and a
// sweep of calls limits, and a cancelled context.
func TestVMLeafMethodsMatchPlain(t *testing.T) {
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	type prog struct {
		name, src string
		every     bool
	}
	progs := []prog{{"loop", methodLoop, true}}
	for _, p := range leafMethodPrograms {
		progs = append(progs, prog{p.name, p.src, false})
	}
	for _, pr := range progs {
		for _, width := range []int{64, 32} {
			t.Run(fmt.Sprintf("%s_%d", pr.name, width), func(t *testing.T) {
				quick := phpProgramWidth(t, pr.src, width)
				plain := unquickened(quick)
				variants := []*Program{quick, unchained(quick)}
				full := plain.Run(vmConfig(t, width))
				for i, v := range variants {
					if got := v.Run(vmConfig(t, width)); show(got) != show(full) {
						t.Fatalf("unlimited run differs (%d)\ngot:   %s\nplain: %s", i, show(got), show(full))
					}
				}
				limits := int(full.Steps) + 2
				stride := 1
				if !pr.every && limits > 900 {
					stride = limits/900 + 1
				}
				for limit := 1; limit <= limits; limit += stride {
					b := vmConfig(t, width)
					b.Steps = int64(limit)
					want := show(plain.Run(b))
					for i, v := range variants {
						a := vmConfig(t, width)
						a.Steps = int64(limit)
						if got := show(v.Run(a)); got != want {
							t.Fatalf("step limit %d differs (%d)\ngot:   %s\nplain: %s", limit, i, got, want)
						}
					}
				}
				for depth := 1; depth <= 4; depth++ {
					for calls := 1; calls <= 130; calls += 3 {
						b := vmConfig(t, width)
						b.Depth, b.Callbacks = depth, calls
						want := show(plain.Run(b))
						for i, v := range variants {
							a := vmConfig(t, width)
							a.Depth, a.Callbacks = depth, calls
							if got := show(v.Run(a)); got != want {
								t.Fatalf("depth %d calls %d differ (%d)\ngot:   %s\nplain: %s", depth, calls, i, got, want)
							}
						}
					}
				}
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				b := vmConfig(t, width)
				b.Context = ctx
				want := show(plain.Run(b))
				for i, v := range variants {
					a := vmConfig(t, width)
					a.Context = ctx
					if got := show(v.Run(a)); got != want {
						t.Fatalf("cancelled run differs (%d)\ngot:   %s\nplain: %s", i, got, want)
					}
				}
			})
		}
	}
}

// methodGuardState runs the method loop and hands check the run's state
// after its loop, with the classes declared and the inline caches filled,
// a frame of run on it, the window of that frame and a new Counter object
// whose properties hold int 2.
func methodGuardState(t *testing.T, check func(s *vmState, fn *vmFunction, win []value, o *object)) {
	t.Helper()
	p := phpProgramWidth(t, methodLoop, 64)
	fi, ok := p.byName["run"]
	if !ok {
		t.Fatal("no run")
	}
	fn := &p.funcs[fi]
	r := p.run(vmConfig(t, 64), func(s *vmState) {
		s.loop()
		c := s.lookupClass("Counter")
		if c == nil {
			t.Error("Counter is not declared")
			return
		}
		ov, err := s.h.instantiate(c)
		if err != nil {
			t.Error(err)
			return
		}
		for i := range ov.object.props.declared {
			ov.object.props.declared[i] = value{kind: valueInt, integer: 2}
		}
		win := make([]value, fn.nvals+fn.locals)
		// The run has ended; the call is made as if it had not.
		ended := s.ended
		s.ended = false
		s.frames = append(s.frames, &vmFrame{fn: fn, regs: win[:fn.nvals], locals: win[fn.nvals:]})
		check(s, fn, win, ov.object)
		s.frames = s.frames[:len(s.frames)-1]
		s.ended = ended
	})
	if r.Err != nil {
		t.Fatal(r.Err)
	}
}

// fastOpOf is the first operation of code in fn's chain.
func fastOpOf(t *testing.T, fn *vmFunction, code uint8) *fastOp {
	t.Helper()
	for j := range fn.fast {
		if fn.fast[j].code == code {
			return &fn.fast[j]
		}
	}
	t.Fatalf("no fast op %d in %s", code, fn.name)
	return nil
}

// TestVMLeafMethodGuards calls fastCallLeaf on the method loop's fCall
// with each object, cache and property state the plain call has to handle:
// it must refuse, changing nothing, and otherwise make the call, write the
// property and buffer the object as a possible cycle root as the plain
// call's releases do (heap.release).
func TestVMLeafMethodGuards(t *testing.T) {
	type state struct {
		s   *vmState
		win []value
		o   *object
		c   *fastCall
		mc  *vmCache
	}
	cases := []struct {
		name string
		ok   bool
		set  func(st *state)
	}{
		{"plain", true, func(*state) {}},
		{"not an object", false, func(st *state) { st.win[st.c.fn] = value{kind: valueInt, integer: 1} }},
		{"closed heap", false, func(st *state) { st.s.h.closed = true }},
		{"lazy", false, func(st *state) { st.o.lazy = &lazyObject{} }},
		{"no method cache", false, func(st *state) { st.mc.method = nil }},
		{"other class", false, func(st *state) { st.mc.class = stdClassBuiltin }},
		{"other scope", false, func(st *state) { st.mc.scope = stdClassBuiltin }},
		{"static", false, func(st *state) { m := *st.mc.method; m.static = true; st.mc.method = &m }},
		{"abstract", false, func(st *state) { m := *st.mc.method; m.abstract = true; st.mc.method = &m }},
		{"native", false, func(st *state) { m := *st.mc.method; m.native = closureInvoke; st.mc.method = &m }},
		{"not of the program", false, func(st *state) { m := *st.mc.method; m.fn = 0; st.mc.method = &m }},
		{"not a leaf", false, func(st *state) {
			m := *st.mc.method
			m.fn = int32(st.s.prog.byName["run"]) + 1
			st.mc.method = &m
		}},
		{"other length", false, func(st *state) { st.c.steps++ }},
		{"array argument", false, func(st *state) { st.win[st.c.args[0]] = value{kind: valueArray, array: &phpArray{}} }},
		{"property cache of another class", false, func(st *state) {
			for i := range st.s.caches {
				if st.s.caches[i].readable {
					st.s.caches[i].class = stdClassBuiltin
				}
			}
		}},
		{"property cache of another scope", false, func(st *state) {
			for i := range st.s.caches {
				if st.s.caches[i].readable {
					st.s.caches[i].scope = nil
				}
			}
		}},
		{"read-only cache", false, func(st *state) {
			for i := range st.s.caches {
				st.s.caches[i].writable = false
			}
		}},
		{"undefined property", false, func(st *state) { st.o.props.declared[0] = value{} }},
		// step, which add reads and does not write (slot 1).
		{"read cache of another class", false, func(st *state) {
			for i := range st.s.caches {
				if st.s.caches[i].readable && st.s.caches[i].slot == 1 {
					st.s.caches[i].class = stdClassBuiltin
				}
			}
		}},
		{"read cache of another scope", false, func(st *state) {
			for i := range st.s.caches {
				if st.s.caches[i].readable && st.s.caches[i].slot == 1 {
					st.s.caches[i].scope = nil
				}
			}
		}},
		{"undefined read", false, func(st *state) { st.o.props.declared[1] = value{} }},
		{"array read", false, func(st *state) { st.o.props.declared[1] = value{kind: valueArray, array: &phpArray{}} }},
		{"reference read", true, func(st *state) {
			st.o.props.declared[1] = value{kind: valueReference, ref: &reference{target: value{kind: valueInt, integer: 2}}}
		}},
		{"array property", false, func(st *state) {
			for i := range st.o.props.declared {
				st.o.props.declared[i] = value{kind: valueArray, array: &phpArray{}}
			}
		}},
		{"typed property", false, func(st *state) {
			for i := range st.s.caches {
				if st.s.caches[i].writable {
					st.s.caches[i].typ = "string"
				}
			}
		}},
	}
	for _, tc := range cases {
		methodGuardState(t, func(s *vmState, fn *vmFunction, win []value, o *object) {
			op := fastOpOf(t, fn, fCall)
			c := &s.prog.fastCalls[op.k]
			if c.cache == 0 || c.leaf != nil {
				t.Fatalf("fCall %+v is not a method call", c)
			}
			// The caches as a hit for this object leaves them, restored
			// after the case.
			saved := append([]vmCache(nil), s.caches...)
			defer copy(s.caches, saved)
			mc := &s.caches[c.cache-1]
			mc.class, mc.scope = o.class, nil
			for i := range s.caches {
				if s.caches[i].readable {
					s.caches[i].class = o.class
				}
			}
			steps := c.steps
			defer func() { c.steps = steps }()
			ov := value{kind: valueObject, object: o}
			win[c.fn] = ov
			win[c.args[0]] = value{kind: valueInt, integer: 5}
			st := &state{s: s, win: win, o: o, c: c, mc: mc}
			tc.set(st)
			closed := s.h.closed
			s.h.closed = false
			_, rooted := s.h.roots[o]
			s.h.closed = closed
			s.h.rootedObject = nil
			calls := s.x.calls
			before := append([]value(nil), win...)
			props := append([]value(nil), o.props.declared...)
			got := s.fastCallLeaf(win, op)
			s.h.closed = false
			o.lazy = nil
			if got != tc.ok {
				t.Fatalf("%s: fastCallLeaf %v, want %v", tc.name, got, tc.ok)
			}
			_, nowRooted := s.h.roots[o]
			if !tc.ok {
				for i := range win {
					if win[i] != before[i] {
						t.Fatalf("%s: refused call changed slot %d", tc.name, i)
					}
				}
				for i := range props {
					if o.props.declared[i] != props[i] {
						t.Fatalf("%s: refused call changed property %d", tc.name, i)
					}
				}
				if s.x.calls != calls || nowRooted != rooted {
					t.Fatalf("%s: refused call counted %d calls, rooted %v", tc.name, s.x.calls-calls, nowRooted)
				}
				return
			}
			// add(5) on n = 2, step = 2: n = 2 + 5*2 = 12.
			want := value{kind: valueInt, integer: 12}
			if win[op.dst] != want || s.x.calls != calls+1 || rooted || !nowRooted {
				t.Fatalf("%s: result %+v, %d calls, rooted %v -> %v", tc.name, win[op.dst], s.x.calls-calls, rooted, nowRooted)
			}
			n := 0
			for i := range o.props.declared {
				if o.props.declared[i] == want {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("%s: %d properties hold the result", tc.name, n)
			}
		})
	}
}

// TestVMPropGetGuards calls fastPropGet on the method loop's fPropGet the
// same way.
func TestVMPropGetGuards(t *testing.T) {
	cases := []struct {
		name string
		ok   bool
		set  func(s *vmState, win []value, op *fastOp, o *object)
	}{
		{"plain", true, func(*vmState, []value, *fastOp, *object) {}},
		{"not an object", false, func(_ *vmState, win []value, op *fastOp, _ *object) { win[op.x] = value{kind: valueInt, integer: 1} }},
		{"closed heap", false, func(s *vmState, _ []value, _ *fastOp, _ *object) { s.h.closed = true }},
		{"lazy", false, func(_ *vmState, _ []value, _ *fastOp, o *object) { o.lazy = &lazyObject{} }},
		{"other class", false, func(s *vmState, _ []value, op *fastOp, _ *object) { s.caches[op.k-1].class = stdClassBuiltin }},
		{"other scope", false, func(s *vmState, _ []value, op *fastOp, _ *object) { s.caches[op.k-1].scope = stdClassBuiltin }},
		{"not readable", false, func(s *vmState, _ []value, op *fastOp, _ *object) { s.caches[op.k-1].readable = false }},
		{"undefined", false, func(s *vmState, _ []value, op *fastOp, o *object) { o.props.declared[s.caches[op.k-1].slot] = value{} }},
		{"array", false, func(s *vmState, _ []value, op *fastOp, o *object) {
			o.props.declared[s.caches[op.k-1].slot] = value{kind: valueArray, array: &phpArray{}}
		}},
	}
	for _, tc := range cases {
		methodGuardState(t, func(s *vmState, fn *vmFunction, win []value, o *object) {
			op := fastOpOf(t, fn, fPropGet)
			pc := &s.caches[op.k-1]
			saved := *pc
			defer func() { *pc = saved }()
			pc.class, pc.scope = o.class, nil
			win[op.x] = value{kind: valueObject, object: o}
			tc.set(s, win, op, o)
			closed := s.h.closed
			s.h.closed = false
			_, rooted := s.h.roots[o]
			s.h.closed = closed
			s.h.rootedObject = nil
			before := append([]value(nil), win...)
			got := s.fastPropGet(win, op)
			s.h.closed = false
			o.lazy = nil
			if got != tc.ok {
				t.Fatalf("%s: fastPropGet %v, want %v", tc.name, got, tc.ok)
			}
			_, nowRooted := s.h.roots[o]
			if !tc.ok {
				for i := range win {
					if win[i] != before[i] {
						t.Fatalf("%s: refused read changed slot %d", tc.name, i)
					}
				}
				if nowRooted != rooted {
					t.Fatalf("%s: refused read rooted the object", tc.name)
				}
				return
			}
			if win[op.dst] != (value{kind: valueInt, integer: 2}) || rooted || !nowRooted {
				t.Fatalf("%s: read %+v, rooted %v -> %v", tc.name, win[op.dst], rooted, nowRooted)
			}
		})
	}
}
