package runtime

import (
	"context"
	"fmt"
	"testing"
)

// Calls of leaf closures in the fast chain (W-17 stage 9B, batch six;
// REQ-001, REQ-025, REQ-026): $f($i) where $f holds a Closure whose body is
// a leaf, its use variables captured by value (fastCallClosure).

// closureLoop is the closure workload's loop, short enough to run under
// every step limit. same is a plain leaf of the closure's length, which
// TestVMLeafClosureGuards puts in place of the closure's function.
const closureLoop = `<?php function same($a) { $a < 1; return $a; } function run() { $k = 3; $f = function ($x) use ($k) { return $x * $k; }; $s = 0; for ($i = 0; $i < 120; $i++) { $s += $f($i); } return $s; } echo run();`

// leafClosurePrograms call leaf closures from loops with values the leaf
// takes and values and closures it must leave to the plain call.
var leafClosurePrograms = []struct{ name, src string }{
	// Closures, arrow functions and static closures with one and two
	// parameters and with no use variable, one or two; the 32-bit and
	// 64-bit overflow edges, floats and a division by zero.
	{"closurecalls", `<?php function run() {
  $k = 3; $m = 7;
  $f = function ($x) use ($k) { return $x * $k; };
  $g = fn($x, $y) => $x - $y + $m;
  $h = static function ($x) { return $x % 5; };
  $two = function ($x) use ($k, $m) { return $x * $k + $m; };
  $s = 0;
  for ($i = 0; $i < 40; $i++) { $s += $f($i); $t = $g($i, $s); $s = $s + $h($t); $u = $two($i); $s = $s + $u; }
  echo $s, "\n";
  for ($i = 0; $i < 5; $i++) { $s += $f($i + 1); $s += $f(5); $s += $f(x: $i); } echo $s, "\n";
  $big = PHP_INT_MAX - 10; $add = function ($x) use ($big) { return $x + $big; };
  for ($i = 0; $i < 20; $i++) { $r = $add($i); } echo $r, "\n";
  $b32 = 2147483640; $add32 = function ($x) use ($b32) { return $x + $b32; };
  for ($i = 0; $i < 20; $i++) { $r = $add32($i); } echo $r, "\n";
  $fl = 1.5; $mf = function ($x) use ($fl) { return $x * $fl; };
  for ($i = 0; $i < 5; $i++) { $r = $mf($i); } echo $r, "\n";
  $z = 0; $md = function ($x) use ($z) { return $x % $z; };
  try { for ($i = 0; $i < 3; $i++) { $r = $md($i); } } catch (DivisionByZeroError $e) { echo "DBZ:", $e->getMessage(), "\n"; }
}
run();`},
	// Use variables and arguments the leaf leaves to the plain call: an
	// implicit capture of an undefined variable, a numeric and a
	// non-numeric string, null, bools, an array and an object captured,
	// an undefined, string and reference argument.
	{"closurerefused", `<?php class D { function __destruct() { echo "~"; } }
function run() {
  $g = fn($x) => $x + $undef;
  for ($i = 0; $i < 3; $i++) { $r = $g($i); } echo $r, "\n";
  $vals = ["5", null, true, false, 2.5, "abc"];
  try { foreach ($vals as $v) { $c = function ($x) use ($v) { return $x + $v; }; for ($i = 0; $i < 2; $i++) { $r = $c($i); } echo $r, ","; } } catch (TypeError $e) { echo $e->getMessage(); }
  echo "\n";
  $a = [1]; $ca = function ($x) use ($a) { return $x < $a; };
  for ($i = 0; $i < 2; $i++) { $r = $ca($i); } echo $r ? "T" : "F", "\n";
  $d = new D; $cd = function ($x) use ($d) { return $x === $d; };
  for ($i = 0; $i < 2; $i++) { $r = $cd($i); } echo $r ? "T" : "F"; $d = null; echo "a"; $cd = null; echo "b\n";
  $one = function ($x) { return $x + 1; };
  for ($i = 0; $i < 2; $i++) { $r = $one($u); } echo $r, "\n";
  $s = "7"; for ($i = 0; $i < 2; $i++) { $r = $one($s); } echo $r, "\n";
  $n = 4; $rr = &$n; for ($i = 0; $i < 2; $i++) { $r = $one($rr); } echo $r, $n, "\n";
}
run();`},
	// Closures the call cannot make without a frame: one bound to $this,
	// one captured by reference, a closure of another length or with
	// more parameters than the call sends, a callable string, an
	// invokable object, Closure::fromCallable and a reassigned variable.
	{"closureother", `<?php function twice($x) { return $x * 2; }
class C { public $b = 10; function make() { return function ($x) { return $x + 1; }; } function __invoke($x) { return $x + $this->b; } }
function run() {
  $c = new C; $f = $c->make();
  for ($i = 0; $i < 3; $i++) { $r = $f($i); } echo $r, "\n";
  $k = 1; $byref = function ($x) use (&$k) { return $x + $k; };
  for ($i = 0; $i < 3; $i++) { $r = $byref($i); $k = $k + 1; } echo $r, "\n";
  $m = 2; $short = function ($x) { return $x + 1; }; $long = function ($x) use ($m) { return $x + $m; };
  $f = $short; for ($i = 0; $i < 3; $i++) { $r = $f($i); if ($i == 1) { $f = $long; } } echo $r, "\n";
  $two = function ($x, $y) { return $x + $y; };
  try { for ($i = 0; $i < 2; $i++) { $r = $two($i); } } catch (ArgumentCountError $e) { echo $e->getMessage(), "\n"; }
  $one = function ($x) { return $x + 1; };
  for ($i = 0; $i < 2; $i++) { $r = $one($i, $i); } echo $r, "\n";
  $z = null; for ($i = 0; $i < 2; $i++) { $nb = $short->bindTo($z); } echo $nb(1), "\n";
  $z = 5; try { for ($i = 0; $i < 2; $i++) { $nb = $short->bindTo($z); } } catch (TypeError $e) { echo "TypeError\n"; }
  try { for ($i = 0; $i < 2; $i++) { $r = $short(y: $i); } } catch (Error $e) { echo $e->getMessage(), "\n"; }
  $f = 'twice'; for ($i = 0; $i < 3; $i++) { $r = $f($i); } echo $r, "\n";
  $f = $c; for ($i = 0; $i < 3; $i++) { $r = $f($i); } echo $r, "\n";
  $f = Closure::fromCallable('twice'); for ($i = 0; $i < 3; $i++) { $r = $f($i); } echo $r, "\n";
}
// The first closure of one parameter argc creates has the steps of $q,
// which takes two: only the count of parameters tells them apart.
function argc() {
  $a = 1; $b = 2; $p = function ($x) use ($a, $b) { return $x + $a; }; $q = function ($x, $y) { return $x + $y; };
  $g = $q;
  try { for ($i = 0; $i < 2; $i++) { $r = $p($i); $r = $g($i); } } catch (ArgumentCountError $e) { echo $e->getMessage(), "\n"; }
}
// A closure that returns a use variable it does not compute with: the
// value is bound into its frame, so an array, an object or a string is the
// plain call's to pass on.
function passcap() {
  $arr = [1, 2]; $pa = function ($x) use ($arr) { $x < 1; return $arr; };
  for ($i = 0; $i < 2; $i++) { $r = $pa($i); } $r[] = 3; echo $arr[1], isset($arr[2]) ? "Y" : "N", $r[2];
  $o = new stdClass; $o->v = 5; $po = function ($x) use ($o) { $x < 1; return $o; };
  for ($i = 0; $i < 2; $i++) { $r = $po($i); } $o = null; $po = null; echo $r->v;
  $str = "s"; $ps = function ($x) use ($str) { $x < 1; return $str; };
  for ($i = 0; $i < 2; $i++) { $r = $ps($i); } echo $r, "\n";
}
run(); argc(); passcap();`},
}

// TestVMLeafClosureShapes checks which closures leafOf takes.
func TestVMLeafClosureShapes(t *testing.T) {
	p := phpProgramWidth(t, leafClosurePrograms[0].src, 64)
	n := 0
	for i := range p.funcs {
		if p.funcs[i].closure {
			n++
			if p.leaves[i] == nil {
				t.Errorf("%s is not a leaf", p.funcs[i].name)
			}
		}
	}
	if n != 8 {
		t.Fatalf("%d closures in closurecalls, want 8", n)
	}
	o := phpProgramWidth(t, leafClosurePrograms[2].src, 64)
	for i := range o.funcs {
		f := &o.funcs[i]
		if !f.closure {
			continue
		}
		// The closure made in C::make is a leaf (its object is checked at
		// the call); the one capturing $k by reference is not.
		byRef := len(f.captures) == 1 && f.captures[0].byRef
		if (o.leaves[i] != nil) == byRef {
			t.Errorf("%s: leaf %v, by reference %v", f.name, o.leaves[i] != nil, byRef)
		}
	}
}

// TestVMLeafClosureTaken checks that the closure loop makes every call
// through fCall, and that the closures of closurecalls are taken where
// their values allow.
func TestVMLeafClosureTaken(t *testing.T) {
	declined := 0
	leafDeclined = func() { declined++ }
	defer func() { leafDeclined = nil }()
	p := phpProgramWidth(t, closureLoop, 64)
	if leafCalls(p) != 1 {
		t.Fatalf("%d fCalls", leafCalls(p))
	}
	if r := p.Run(vmConfig(t, 64)); r.Err != nil || string(r.Output) != "21420" || declined != 0 {
		t.Fatalf("%v %q, %d declined", r.Err, r.Output, declined)
	}
	declined = 0
	q := phpProgramWidth(t, leafClosurePrograms[0].src, 64)
	if r := q.Run(vmConfig(t, 64)); r.Err != nil {
		t.Fatal(r.Err)
	}
	// The overflowing, float and division loops refuse their last calls.
	if declined == 0 || declined > 40 {
		t.Fatalf("%d closure calls declined", declined)
	}
}

// TestVMLeafClosuresMatchPlain runs the closure programs three ways under
// every step limit (sampled for the long ones), every frames limit and a
// sweep of calls limits, and a cancelled context.
func TestVMLeafClosuresMatchPlain(t *testing.T) {
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	type prog struct {
		name, src string
		every     bool
	}
	progs := []prog{{"loop", closureLoop, true}}
	for _, p := range leafClosurePrograms {
		progs = append(progs, prog{p.name, p.src, false})
	}
	for _, pr := range progs {
		for _, width := range []int{64, 32} {
			t.Run(fmt.Sprintf("%s_%d", pr.name, width), func(t *testing.T) {
				quick := phpProgramWidth(t, pr.src, width)
				if leafCalls(quick) == 0 {
					t.Fatal("no fCall in the program")
				}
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

// TestVMLeafClosureGuards calls fastCallLeaf on the closure loop's fCall
// with each closure and use variable the plain call has to handle: it must
// refuse, changing nothing, where the call would bind something the leaf
// does not see, and otherwise make the call and buffer the closure as a
// possible cycle root as the plain call's releases do (heap.release).
func TestVMLeafClosureGuards(t *testing.T) {
	p := phpProgramWidth(t, closureLoop, 64)
	var fn *vmFunction
	var op *fastOp
	for i := range p.funcs {
		for j := range p.funcs[i].fast {
			if p.funcs[i].fast[j].code == fCall {
				fn, op = &p.funcs[i], &p.funcs[i].fast[j]
			}
		}
	}
	ci := -1
	for i := range p.funcs {
		if p.funcs[i].closure {
			ci = i
		}
	}
	if op == nil || ci < 0 || p.leaves[ci] == nil {
		t.Fatal("no closure fCall")
	}
	if lf := p.leaves[p.byName["same"]]; lf == nil || lf.closure || lf.steps != p.leaves[ci].steps || lf.params != 1 {
		t.Fatalf("same is not a plain leaf of the closure's length: %+v", lf)
	}
	c := &p.fastCalls[op.k]
	if c.leaf != nil || len(c.args) != 1 {
		t.Fatalf("fCall %+v is not a closure call", c)
	}
	three := value{kind: valueInt, integer: 3}
	cases := []struct {
		name string
		ok   bool
		set  func(s *vmState, cd *closureData, win []value)
	}{
		{"plain", true, func(*vmState, *closureData, []value) {}},
		{"fake", false, func(_ *vmState, cd *closureData, _ []value) { cd.fake = true }},
		{"native", false, func(_ *vmState, cd *closureData, _ []value) { cd.native = closureInvoke }},
		{"magic", false, func(_ *vmState, cd *closureData, _ []value) { cd.magic = "m" }},
		{"bound", false, func(s *vmState, cd *closureData, _ []value) {
			o, err := s.h.newObjectShell(closureBuiltin)
			if err != nil {
				t.Fatal(err)
			}
			cd.this = o.object
		}},
		{"other function", false, func(_ *vmState, cd *closureData, _ []value) { cd.fn = &p.funcs[0] }},
		{"foreign function", false, func(_ *vmState, cd *closureData, _ []value) {
			dup := *cd.fn
			cd.fn = &dup
		}},
		{"plain function", false, func(_ *vmState, cd *closureData, _ []value) {
			cd.fn, cd.captures = &p.funcs[p.byName["same"]], nil
		}},
		{"captures", false, func(_ *vmState, cd *closureData, _ []value) { cd.captures = append(cd.captures, three) }},
		{"undefined capture", false, func(_ *vmState, cd *closureData, _ []value) { cd.captures[0] = value{} }},
		{"array capture", false, func(_ *vmState, cd *closureData, _ []value) {
			cd.captures[0] = value{kind: valueArray, array: &phpArray{}}
		}},
		{"float capture", true, func(_ *vmState, cd *closureData, _ []value) {
			cd.captures[0] = value{kind: valueFloat, floating: 0.5}
		}},
		{"not a closure", false, func(_ *vmState, _ *closureData, win []value) { win[c.fn] = three }},
		{"closed heap", false, func(s *vmState, _ *closureData, _ []value) { s.h.closed = true }},
		{"cancelled", false, func(s *vmState, _ *closureData, _ []value) {
			done := make(chan struct{})
			close(done)
			s.done = done
		}},
	}
	for _, tc := range cases {
		h, err := newHeap(64)
		if err != nil {
			t.Fatal(err)
		}
		win := make([]value, fn.nvals+fn.locals)
		win[c.args[0]] = value{kind: valueInt, integer: 14}
		f := &vmFrame{fn: fn, regs: win[:fn.nvals], locals: win[fn.nvals:]}
		x := &execution{frames: make([]executionFrame, 1), limits: executionLimits{depth: 10, callbacks: 100, output: 1}}
		s := &vmState{prog: p, x: x, h: h, frames: []*vmFrame{f}}
		cv, err := s.newClosure(closureData{fn: &p.funcs[ci], captures: []value{three}})
		if err != nil {
			t.Fatal(err)
		}
		win[c.fn] = cv
		tc.set(s, cv.object.closure, win)
		closed := h.closed
		h.closed = false
		roots := len(h.roots)
		refs := cv.object.refcount
		h.closed = closed
		before := append([]value(nil), win...)
		got := s.fastCallLeaf(win, op)
		if got != tc.ok {
			t.Fatalf("%s: fastCallLeaf %v, want %v", tc.name, got, tc.ok)
		}
		if cv.object.refcount != refs {
			t.Fatalf("%s: closure count %d, want %d", tc.name, cv.object.refcount, refs)
		}
		if !tc.ok {
			for i := range win {
				if win[i] != before[i] {
					t.Fatalf("%s: refused call changed slot %d", tc.name, i)
				}
			}
			if x.calls != 0 || len(h.roots) != roots {
				t.Fatalf("%s: refused call counted %d calls, %d roots", tc.name, x.calls, len(h.roots)-roots)
			}
			continue
		}
		want := value{kind: valueInt, integer: 42}
		if tc.name == "float capture" {
			want = value{kind: valueFloat, floating: 7}
		}
		if x.calls != 1 || win[op.dst] != want {
			t.Fatalf("%s: %d calls, result %+v, want %+v", tc.name, x.calls, win[op.dst], want)
		}
		if _, ok := h.roots[cv.object]; !ok || h.rootedObject != cv.object {
			t.Fatalf("%s: the closure is not buffered as a possible root", tc.name)
		}
	}
}
