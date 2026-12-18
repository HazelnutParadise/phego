package runtime

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

// bucketPoolPrograms leave bucket chunks and bucket lists in every state a
// run can: large packed arrays, holes, removed elements, references into
// elements, foreach by reference, nested arrays, arrays that turn from
// packed to keyed, arrays still held when the run stops, and arrays whose
// holes a later run reads. Each also reads what it built, so a chunk or a
// list that came back dirty from another run shows in the output.
var bucketPoolPrograms = []struct {
	name, src string
	steps     int64
}{
	{name: "packed", src: `<?php function n($a) { $c = 0; foreach ($a as $v) { $c++; } return $c; } function f($n) { $a = []; for ($i = 0; $i < $n; $i++) { $a[] = "v$i"; } return $a; } $a = f(3000); echo n($a), $a[0], $a[2999], "\n"; return $a[1500];`},
	{name: "holes", src: `<?php function n($a) { $c = 0; foreach ($a as $v) { $c++; } return $c; } $a = []; for ($i = 0; $i < 200; $i += 3) { $a[$i] = $i; } $s = ""; for ($i = 0; $i < 200; $i++) { $s .= isset($a[$i]) ? "1" : "0"; } echo $s, "\n"; unset($a[3], $a[198]); echo n($a), isset($a[3]) ? "S" : "u", "\n"; $a[] = "n"; foreach ($a as $k => $v) { $last = $k; } echo $last, "\n"; return n($a);`},
	{name: "refs", src: `<?php function n($a) { $c = 0; foreach ($a as $v) { $c++; } return $c; } $a = []; for ($i = 0; $i < 100; $i++) { $a[] = $i; } $r = &$a[50]; $r = "x"; foreach ($a as &$v) { if ($v !== "x") { $v = $v * 2; } } unset($v); echo $a[50], $a[99], "\n"; $b = $a; $b[] = 1; echo n($a), n($b), "\n"; return $a[10];`},
	{name: "nested", src: `<?php function n($a) { $c = 0; foreach ($a as $v) { $c++; } return $c; } $m = []; for ($i = 0; $i < 60; $i++) { $m[$i % 7][] = [$i, "s$i"]; } echo n($m), n($m[3]), $m[6][8][1], "\n"; $m["k"] = 1; unset($m[0]); foreach ($m as $k => $v) { echo $k, ","; } echo "\n"; return n($m[5]);`},
	{name: "objects", src: `<?php class N { public $v; function __construct($v) { $this->v = $v; } function __destruct() { echo "d", $this->v; } } $a = []; for ($i = 0; $i < 40; $i++) { $a[] = new N($i % 5); } unset($a[3]); for ($i = 10; $i < 40; $i++) { unset($a[$i]); } echo "\n", $a[4]->v, "\n"; return 1;`},
	{name: "held", src: `<?php function l($n, $a) { $a[] = $n; return l($n + 1, $a); } $a = []; for ($i = 0; $i < 500; $i++) { $a[] = $i; } l(0, $a);`, steps: 4000},
	{name: "uncaught", src: `<?php $a = []; for ($i = 0; $i < 300; $i++) { $a[] = [$i]; } throw new Exception("boom" . $a[299][0]);`},
}

// TestBucketPoolConcurrentRuns runs the array programs and the scratch
// programs from 16 goroutines at once, so each run takes bucket chunks and
// lists another run just gave back. Every run must end exactly as the same
// program did alone (W-17 stage 9B; REQ-001, REQ-025). Run it with -race.
func TestBucketPoolConcurrentRuns(t *testing.T) {
	type prog struct {
		name  string
		p     *Program
		steps int64
		want  vmScratchOutcome
	}
	var progs []prog
	add := func(name, src string, steps int64) {
		p := phpProgram(t, src)
		want := vmScratchRun(t, p, steps)
		if again := vmScratchRun(t, p, steps); again != want {
			t.Fatalf("%s: a second run differs: %+v, first %+v", name, again, want)
		}
		progs = append(progs, prog{name, p, steps, want})
	}
	for _, c := range bucketPoolPrograms {
		add(c.name, c.src, c.steps)
	}
	for _, c := range vmScratchPrograms {
		add("scratch/"+c.name, c.src, c.steps)
	}
	for _, p := range progs[:len(bucketPoolPrograms)] {
		want := Completed
		switch p.name {
		case "held":
			want = LimitExceeded
		case "uncaught":
			want = UncaughtThrowable
		}
		if p.want.end != want {
			t.Fatalf("%s ended %v (%s), want %v", p.name, p.want.end, p.want.err, want)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 120; i++ {
				p := progs[(g*5+i)%len(progs)]
				if got := vmScratchRun(t, p.p, p.steps); got != p.want {
					errs <- fmt.Errorf("goroutine %d run %d of %s: %+v, want %+v", g, i, p.name, got, p.want)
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

// TestBucketPoolRecycledZero checks what the pools receive: after a run
// whose request closed, every bucket chunk and every bucket list the heap
// made is zero over its whole capacity and the heap keeps none of them; a
// run whose request did not close keeps them out of the pools untouched.
func TestBucketPoolRecycledZero(t *testing.T) {
	for _, c := range bucketPoolPrograms {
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
				res := x.run(cfg.Cleanup, func(*execution) completion { return s.body((*vmState).loop) })
				if !res.cleanupComplete {
					t.Fatal("the request did not close")
				}
				h := s.h
				blocks := append([][]bucket(nil), h.bucketBlocks...)
				lists := make([][]*bucket, len(h.bucketLists))
				for i, l := range h.bucketLists {
					lists[i] = l[:cap(l)]
				}
				if len(blocks) == 0 || len(lists) == 0 {
					t.Fatalf("the run made %d chunks and %d lists", len(blocks), len(lists))
				}
				dirty := func() bool {
					for _, b := range blocks {
						for i := range b {
							if b[i] != (bucket{}) {
								return true
							}
						}
					}
					for _, l := range lists {
						for _, e := range l {
							if e != nil {
								return true
							}
						}
					}
					return false
				}
				before := dirty()
				s.recycle(clean)
				if clean {
					if dirty() {
						t.Fatal("a recycled chunk or list is not zero")
					}
					if h.bucketBlocks != nil || h.bucketLists != nil || h.bucketSpare != nil {
						t.Fatal("the heap still refers to its recycled chunks or lists")
					}
				} else {
					if dirty() != before || len(h.bucketBlocks) != len(blocks) || len(h.bucketLists) != len(lists) {
						t.Fatal("a run whose request did not close gave back its chunks or lists")
					}
				}
			}
		})
	}
}

// TestBucketPoolTakesZero checks the pools hand out what they were given:
// a chunk or a list taken after a recycle is zero and has the size asked
// for, whatever the run left in it.
func TestBucketPoolTakesZero(t *testing.T) {
	p := phpProgram(t, bucketPoolPrograms[0].src)
	for i := 0; i < 4; i++ {
		vmScratchRun(t, p, 0)
		for _, n := range []int{5, 13, 21} {
			c := takeBucketChunk(n)
			if len(c) != n {
				t.Fatalf("chunk of %d has %d buckets", n, len(c))
			}
			for j := range c {
				if c[j] != (bucket{}) {
					t.Fatalf("chunk of %d has a used bucket at %d", n, j)
				}
			}
		}
		h := &heap{}
		a := &phpArray{owner: h}
		a.growBuckets(3000)
		if cap(a.buckets) != 4096 || len(a.buckets) != 0 {
			t.Fatalf("list for 3000 entries has len %d cap %d", len(a.buckets), cap(a.buckets))
		}
		for j, e := range a.buckets[:cap(a.buckets)] {
			if e != nil {
				t.Fatalf("taken list has an entry at %d", j)
			}
		}
	}
}
