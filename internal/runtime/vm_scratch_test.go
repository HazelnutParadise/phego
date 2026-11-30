package runtime

import (
	"bytes"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

// vmScratchPrograms end in different ways and leave different things in a
// run's scratch memory: scalars, strings, arrays, objects, a call depth
// past the pooled frame block, a generator, an uncaught error, exit and a
// step limit that stops the run with live frames.
var vmScratchPrograms = []struct {
	name, src string
	steps     int64
}{
	{name: "scalars", src: `<?php function f($a, $b) { return $a . ":" . $b; } echo f("x", 1), "\n"; return 7;`},
	{name: "deep", src: `<?php function d($n, $s) { if ($n == 0) { return $s; } return d($n - 1, $s . $n); } echo d(40, "s"), "\n"; return 40;`},
	{name: "arrays", src: `<?php function g($n) { $a = []; for ($i = 0; $i < $n; $i++) { $a["k$i"] = [$i, "v$i"]; } return $a; } $r = g(20); echo $r["k19"][0], $r["k7"][1], "\n"; return $r["k3"];`},
	{name: "objects", src: `<?php class P { public $v; function __construct($v) { $this->v = $v; } function __destruct() { echo "d", $this->v, "\n"; } } function h() { $p = new P("a"); $q = new P("b"); return $q; } $k = h(); echo $k->v, "\n"; return 1;`},
	{name: "generator", src: `<?php function gen($n) { for ($i = 0; $i < $n; $i++) { yield "k$i" => [$i]; } } $s = 0; foreach (gen(30) as $k => $v) { $s += $v[0]; } echo $s, "\n"; return $s;`},
	// b reads, in frames a just left, variables a set: a window that came
	// back dirty would show as "S".
	{name: "stale", src: `<?php function a($n) { $p = "x$n"; $q = [$p]; $r = 1.5 * $n; if ($n > 0) { a($n - 1); } } function b($n) { echo isset($p) ? "S" : "u", isset($q) ? "S" : "u", isset($r) ? "S" : "u"; if ($n > 0) { b($n - 1); } } b(20); a(20); b(20); echo "\n"; return 2;`},
	{name: "uncaught", src: `<?php function t($x) { $keep = [$x, "held"]; throw new Exception("boom" . $x); } echo "before\n"; t(3);`},
	{name: "exit", src: `<?php function e($x) { $keep = ["held", $x]; exit(3); } echo "before\n"; e(1);`},
	{name: "limit", src: `<?php function l($n) { $keep = ["held", $n]; return l($n + 1); } l(0);`, steps: 500},
}

type vmScratchOutcome struct {
	end    RunEnd
	exit   int
	output string
	ret    string
	steps  int64
	err    string
}

func vmScratchRun(t testing.TB, p *Program, steps int64) vmScratchOutcome {
	cfg := vmConfig(t, 64)
	cfg.Steps = steps
	res := p.Run(cfg)
	o := vmScratchOutcome{end: res.End, exit: res.ExitCode, output: string(res.Output), ret: encodeSnapshot(res.Return), steps: res.Steps}
	if res.Err != nil {
		o.err = res.Err.Error()
	}
	return o
}

// TestVMScratchConcurrentRuns runs programs that end in every way from 16
// goroutines at once, interleaved so that each run takes scratch memory
// another program just gave back. Every run must end exactly as the same
// program did alone (W-17 stage 9B; REQ-001, REQ-025). Run it with -race.
func TestVMScratchConcurrentRuns(t *testing.T) {
	progs := make([]*Program, len(vmScratchPrograms))
	want := make([]vmScratchOutcome, len(vmScratchPrograms))
	for i, c := range vmScratchPrograms {
		progs[i] = phpProgram(t, c.src)
		want[i] = vmScratchRun(t, progs[i], c.steps)
		if again := vmScratchRun(t, progs[i], c.steps); again != want[i] {
			t.Fatalf("%s: a second run differs: %+v, first %+v", c.name, again, want[i])
		}
	}
	for i, c := range vmScratchPrograms {
		ends := map[string]RunEnd{"uncaught": UncaughtThrowable, "exit": Exited, "limit": LimitExceeded}
		wantEnd, ok := ends[c.name]
		if !ok {
			wantEnd = Completed
		}
		if want[i].end != wantEnd {
			t.Fatalf("%s ended %v (%s), want %v", c.name, want[i].end, want[i].err, wantEnd)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 160; i++ {
				k := (g + i) % len(progs)
				if got := vmScratchRun(t, progs[k], vmScratchPrograms[k].steps); got != want[k] {
					errs <- fmt.Errorf("goroutine %d run %d of %s: %+v, want %+v", g, i, vmScratchPrograms[k].name, got, want[k])
					return
				}
			}
		}(g)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// TestVMScratchRecycledZero checks what the pool receives: after a run of
// each program, whichever way it ended, the scratch it used holds nothing,
// and a run whose request did not close keeps its scratch out of the pool
// untouched.
func TestVMScratchRecycledZero(t *testing.T) {
	for _, c := range vmScratchPrograms {
		t.Run(c.name, func(t *testing.T) {
			p := phpProgram(t, c.src)
			for _, clean := range []bool{true, false} {
				cfg := vmConfig(t, 64)
				cfg.Steps = c.steps
				var out bytes.Buffer
				cfg.Output = &out
				x, err := newExecution(cfg.Context, cfg.Request, cfg.IntWidth, cfg.Output, executionLimits{depth: cfg.Depth, callbacks: cfg.Callbacks, output: cfg.OutputBytes})
				if err != nil {
					t.Fatal(err)
				}
				s := newVMState(p, x, cfg)
				sc := s.mem
				if sc == nil {
					t.Fatal("the run has no scratch")
				}
				res := x.run(cfg.Cleanup, func(*execution) completion { return s.body((*vmState).loop) })
				if !res.cleanupComplete {
					t.Fatal("the request did not close")
				}
				if sc.block[0].fn == nil {
					t.Fatal("the run did not use its scratch frames")
				}
				s.recycle(clean)
				if s.mem != nil || s.frames != nil || s.frameObjs != nil || s.vals.cur != nil || s.locs.cur != nil || s.elems.cur != nil {
					t.Fatal("the state still refers to its scratch")
				}
				if zero := reflect.DeepEqual(sc, new(vmScratch)); zero != clean {
					t.Fatalf("recycle(%v) left the scratch zero=%v", clean, zero)
				}
			}
		})
	}
}
