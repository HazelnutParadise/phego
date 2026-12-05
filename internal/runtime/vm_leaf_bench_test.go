package runtime

import (
	"context"
	"testing"
)

// BenchmarkVMLeafCalls times loops around a call that batch four of W-17
// stage 9 B (REQ-001, REQ-025, REQ-026) runs as an fCall, in the three
// ways such a call can go: every round on the fast path (numbers), every
// round on the plain path (strings, which a run turns off after a streak
// of refusals so the loop runs as it did before batch four), and on the
// fast path with a refusal every 400 rounds (which keeps the fCall on;
// its values come from an array filled first, since a conditional
// expression in the timed loop would leave it without a chain).
// The before tree has no fCall: all three run the plain call there.
func BenchmarkVMLeafCalls(b *testing.B) {
	cases := []struct {
		name string
		src  string
		want int64
	}{
		{"taken", `<?php
function lt($a, $b) { return $a < $b; }
function run() {
    $m = 1000; $c = 0;
    for ($i = 0; $i < 2000; $i++) { $r = lt($i, $m); $c = $c + $i; }
    return $c;
}
return run();`, 1999000},
		{"declined", `<?php
function lt($a, $b) { return $a < $b; }
function run() {
    $x = "apple"; $y = "banana"; $c = 0;
    for ($i = 0; $i < 2000; $i++) { $r = lt($x, $y); $c = $c + $i; }
    return $c;
}
return run();`, 1999000},
		{"sometimes", `<?php
function lt($a, $b) { return $a < $b; }
function run() {
    $m = 1000; $c = 0; $v = [];
    for ($i = 0; $i < 2000; $i++) { $v[] = $i % 400 == 0 ? "s" : $i; }
    for ($i = 0; $i < 2000; $i++) { $x = $v[$i]; $r = lt($x, $m); $c = $c + $i; }
    return $c;
}
return run();`, 1999000},
	}
	for _, c := range cases {
		p := phpProgram(b, c.src)
		b.Run(c.name, func(b *testing.B) {
			cfg := vmConfig(b, 64)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cfg.Context = ctx
			res := p.Run(cfg)
			if res.End != Completed || res.Return != any(c.want) {
				b.Fatalf("%v %v: returned %v, want %v", res.End, res.Err, res.Return, c.want)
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
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/2000, "ns/elem")
		})
	}
}
