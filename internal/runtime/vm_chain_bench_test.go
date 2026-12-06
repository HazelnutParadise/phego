package runtime

import (
	"context"
	"testing"
)

// BenchmarkVMChainRefusals times loops that batch six of W-17 stage 9 B
// (REQ-001, REQ-025, REQ-026) closes into a cycle of the chain but whose
// rounds leave it at once on an operand check: a property holding an
// array or an object, a dynamic property, a property or method of two
// classes in turn, a closure that is no leaf, a string callable, and a
// foreach over objects. Before batch six none of them formed a cycle. A
// run turns such a cycle off after a streak of refusals (fastRefused), so
// each should run as the before tree does. The independent review of
// batch six measured the version without that switch 6% to 11% slower.
func BenchmarkVMChainRefusals(b *testing.B) {
	const n = 20000
	cases := []struct{ name, src string }{
		{"array_prop", `<?php class A { public $arr = [1, 2]; }
function run() { $o = new A; $s = 0; for ($i = 0; $i < 20000; $i++) { $t = $o->arr; $s = $s + $i; } return $s; }
return run();`},
		{"object_prop", `<?php class N { public $child; }
function run() { $o = new N; $o->child = new N; $s = 0; for ($i = 0; $i < 20000; $i++) { $c = $o->child; $s = $s + $i; } return $s; }
return run();`},
		{"dynamic_prop", `<?php
function run() { $o = new stdClass; $o->v = 2; $s = 0; for ($i = 0; $i < 20000; $i++) { $s = $s + $o->v; } return $s; }
return run();`},
		{"poly_prop", `<?php class A { public $v = 1; } class B { public $v = 2; }
function run() { $os = [new A, new B]; $s = 0; for ($i = 0; $i < 20000; $i++) { $o = $os[$i % 2]; $s = $s + $o->v; } return $s; }
return run();`},
		{"poly_method", `<?php class A { public $n = 1; function g($x) { return $this->n + $x; } } class B { public $n = 2; function g($x) { return $this->n + $x; } }
function run() { $os = [new A, new B]; $s = 0; for ($i = 0; $i < 20000; $i++) { $o = $os[$i % 2]; $s = $s + $o->g($i); } return $s; }
return run();`},
		{"bound_closure", `<?php class C { function mk() { return function ($x) { return $x + 1; }; } }
function run() { $f = (new C)->mk(); $s = 0; for ($i = 0; $i < 20000; $i++) { $s = $s + $f($i); } return $s; }
return run();`},
		{"string_callable", `<?php function inc($x) { return $x + 1; }
function run() { $f = 'inc'; $s = 0; for ($i = 0; $i < 20000; $i++) { $s = $s + $f($i); } return $s; }
return run();`},
		{"foreach_objects", `<?php class N { public $v = 1; }
function run() { $ns = []; for ($i = 0; $i < 100; $i++) { $ns[] = new N; } $s = 0; for ($r = 0; $r < 200; $r++) { foreach ($ns as $n) { $s = $s + $n->v; } } return $s; }
return run();`},
		{"foreach_method", `<?php class N { public $v = 1; function g($x) { return $this->v + $x; } }
function run() { $ns = []; for ($i = 0; $i < 100; $i++) { $ns[] = new N; } $s = 0; for ($r = 0; $r < 200; $r++) { foreach ($ns as $n) { $s = $s + $n->g($r); } } return $s; }
return run();`},
	}
	for _, c := range cases {
		p := phpProgram(b, c.src)
		b.Run(c.name, func(b *testing.B) {
			cfg := vmConfig(b, 64)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cfg.Context = ctx
			if res := p.Run(cfg); res.End != Completed {
				b.Fatalf("%v %v", res.End, res.Err)
			}
			req := make([]*Request, b.N)
			for i := range req {
				req[i] = readyRequest(b)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cfg.Request = req[i]
				p.Run(cfg)
			}
			b.StopTimer()
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/n, "ns/elem")
		})
	}
}
