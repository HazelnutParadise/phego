package runtime

import (
	"context"
	"fmt"
	"testing"
)

// chainOffPrograms close a cycle of the chain whose rounds leave it at once
// on an operand check, so a run turns the cycle off (fastRefused) and runs
// the function's code with it unchained (fastOffCode). W-17 stage 9 B
// batch six; REQ-001, REQ-025, REQ-026. Each runs enough rounds for a
// streak, then keeps going on the run's own copy of the code.
var chainOffPrograms = []struct{ name, src string }{
	{"array_prop", `<?php class A { public $arr = [1, 2]; }
function run() { $o = new A; $s = 0; for ($i = 0; $i < 60; $i++) { $t = $o->arr; $s = $s + $i; } return $s + $t[1]; }
echo run(), "\n";`},
	{"object_prop", `<?php class N { public $child; public $v = 3; }
function run() { $o = new N; $o->child = new N; $s = 0; for ($i = 0; $i < 60; $i++) { $c = $o->child; $s = $s + $c->v; } return $s; }
echo run(), "\n";`},
	{"dynamic_prop", `<?php
function run() { $o = new stdClass; $o->v = 2; $s = 0; for ($i = 0; $i < 60; $i++) { $s = $s + $o->v; } $o->v = 5; for ($i = 0; $i < 60; $i++) { $s = $s + $o->v; } return $s; }
echo run(), "\n";`},
	{"poly_method", `<?php class A { public $n = 1; function g($x) { return $this->n + $x; } } class B { public $n = 2; function g($x) { return $this->n * $x; } }
function run() { $os = [new A, new B]; $s = 0; for ($i = 0; $i < 60; $i++) { $o = $os[$i % 2]; $s = $s + $o->g($i); } return $s; }
echo run(), "\n";`},
	{"string_callable", `<?php function inc($x) { return $x + 1; }
function run() { $f = 'inc'; $s = 0; for ($i = 0; $i < 60; $i++) { $s = $s + $f($i); } return $s; }
echo run(), "\n";`},
	{"foreach_objects", `<?php class N { public $v = 1; function __construct($v) { $this->v = $v; } }
function run() { $ns = []; for ($i = 0; $i < 20; $i++) { $ns[] = new N($i); } $s = 0; for ($r = 0; $r < 3; $r++) { foreach ($ns as $n) { $s = $s + $n->v; } } return $s; }
echo run(), "\n";`},
	// Two loops of one function: the first turns its cycle off and the
	// run copies the code; the second still chains on that copy until it
	// turns off too and the copy is made again. The function runs twice,
	// the second time on the run's copy from the start.
	{"two_cycles", `<?php class A { public $arr = [1]; public $v = 2; }
function run($k) { $o = new A; $s = 0;
  for ($i = 0; $i < 40; $i++) { $t = $o->arr; $s = $s + $i; }
  for ($i = 0; $i < 40; $i++) { $s = $s + $o->v * $k; }
  $p = new stdClass; $p->w = 1;
  for ($i = 0; $i < 40; $i++) { $s = $s + $p->w; }
  return $s; }
echo run(1), " ", run(2), "\n";`},
	// A recursive function whose loop turns off in the innermost frame:
	// the outer frames resume on the run's copy after their call returns.
	{"recursive", `<?php class A { public $arr = [1]; }
function rec($d) { $o = new A; $s = 0;
  if ($d > 0) { $s = rec($d - 1); }
  for ($i = 0; $i < 30; $i++) { $t = $o->arr; $s = $s + $i; }
  return $s; }
echo rec(3), "\n";`},
}

func TestVMChainTurnsOff(t *testing.T) {
	n := 0
	fastTurnedOff = func() { n++ }
	defer func() { fastTurnedOff = nil }()
	for _, pr := range chainOffPrograms {
		n = 0
		p := phpProgramWidth(t, pr.src, 64)
		if r := p.Run(vmConfig(t, 64)); r.End != Completed {
			t.Fatalf("%s: %v %v", pr.name, r.End, r.Err)
		}
		// A dynamic property and a string callable form no cycle (their
		// read and call are no fast operations): they only check that
		// the run's code stays the function's.
		if n == 0 && pr.name != "dynamic_prop" && pr.name != "string_callable" {
			t.Errorf("%s: no cycle turned off", pr.name)
		}
		// The unchained program has no cycle to turn off.
		n = 0
		unchained(p).Run(vmConfig(t, 64))
		if n != 0 {
			t.Errorf("%s: unchained program turned %d cycles off", pr.name, n)
		}
	}
	// A loop whose rounds stay on the chain is never turned off.
	n = 0
	p := phpProgramWidth(t, `<?php class A { public $v = 2; }
function run() { $o = new A; $s = 0; for ($i = 0; $i < 500; $i++) { $s = $s + $o->v; } return $s; } echo run();`, 64)
	p.Run(vmConfig(t, 64))
	if n != 0 {
		t.Errorf("a loop on the chain turned %d cycles off", n)
	}
	// Refusals far apart (here one every 600 rounds, each round of the
	// chain running more than leafGap steps between them) keep it on.
	n = 0
	p = phpProgramWidth(t, `<?php class A { public $v = 2; } class B { public $v = 3; }
function run() { $a = new A; $b = new B; $s = 0; for ($i = 0; $i < 6000; $i++) { $o = $i % 600 == 0 ? $b : $a; $s = $s + $o->v; } return $s; } echo run();`, 64)
	p.Run(vmConfig(t, 64))
	if n != 0 {
		t.Errorf("refusals far apart turned %d cycles off", n)
	}
}

// TestVMChainOffMatchesPlain compares the programs above, whose cycles a
// run turns off part way, with the plain program under every step limit,
// frame and call limits, and a cancelled run, at both widths.
func TestVMChainOffMatchesPlain(t *testing.T) {
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	for _, pr := range chainOffPrograms {
		for _, width := range []int{64, 32} {
			t.Run(fmt.Sprintf("%s_%d", pr.name, width), func(t *testing.T) {
				quick := phpProgramWidth(t, pr.src, width)
				plain := unquickened(quick)
				variants := []*Program{quick, unchained(quick)}
				full := plain.Run(vmConfig(t, width))
				if full.End != Completed {
					t.Fatalf("plain run: %v %v", full.End, full.Err)
				}
				for i, v := range variants {
					if got := v.Run(vmConfig(t, width)); show(got) != show(full) {
						t.Fatalf("unlimited run differs (%d)\ngot:   %s\nplain: %s", i, show(got), show(full))
					}
				}
				limits := int(full.Steps) + 2
				stride := limits/1500 + 1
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
				for depth := 1; depth <= 5; depth++ {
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
