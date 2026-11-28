package runtime

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// W-17 stage 8B: REQ-001, REQ-016, REQ-025, REQ-026; T-029..T-032 stay
// not_run. Boundaries of resuming a generator from the instruction loop:
// a step budget that runs out at every step, a cancellation between
// yields, registers kept without liveness facts and deep chains of
// resumes. The step and cancellation sweeps compare with a record made on
// main before stage 8B (testdata/vm-stage8b-resume.golden): the resume
// moved into the loop, and what PHP code and the host see must not move
// with it. PHEGO_UPDATE_GOLDEN=1 rewrites the record.

// vmResumePrograms are small programs that resume generators in every way
// the instruction loop does: foreach, yield from, the methods, throw() and
// destruction in a finally block, with destructors along the way.
var vmResumePrograms = []struct{ name, src string }{
	{"foreach", `<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n},"; } }
function gen() { $d = new D(1); for ($i = 0; $i < 3; $i++) { yield $i => new D($i + 10); } return 7; }
$g = gen();
foreach ($g as $k => $v) { echo "$k:{$v->n},"; }
echo $g->getReturn(), "\n";
`},
	{"yieldfrom", `<?php
function inner() { yield 1; yield 2; return 3; }
function outer() { $r = yield from inner(); echo "r$r,"; yield from [4, 5]; yield 6; }
foreach (outer() as $k => $v) { echo "$k=$v,"; }
echo "\n";
`},
	{"send", `<?php
function acc() { $s = 0; while (true) { $v = yield $s; if ($v === null) { return $s; } $s += $v; } }
$g = acc();
echo $g->current(), ",";
for ($i = 1; $i <= 3; $i++) { echo $g->send($i), ","; }
$g->send(null);
echo $g->getReturn(), "\n";
`},
	{"methods", `<?php
function g() { $x = yield 1 => "a"; echo "x$x,"; yield 2 => "b"; }
$a = g();
$a->next();
echo $a->key(), $a->current(), ",";
$b = g();
echo $b->valid() ? "v," : "n,";
echo $b->send("s"), "\n";
`},
	{"throw", `<?php
function t() { try { yield 1; } catch (Exception $e) { echo "caught ", $e->getMessage(), ","; yield 2; } finally { echo "fin,"; } }
$g = t();
$g->current();
echo $g->throw(new Exception("e")), ",";
$g->next();
function u() { yield 1; throw new Exception("out"); }
try { foreach (u() as $v) { echo "u$v,"; } } catch (Exception $e) { echo "main ", $e->getMessage(), "\n"; }
`},
	{"destroy", `<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n},"; } }
function gen() { $d = new D(1); try { while (true) { yield new D(2); } } finally { echo "fin,"; } }
foreach (gen() as $v) { break; }
function inner() { $d = new D(3); try { yield 1; yield 2; } finally { echo "ifin,"; } }
function outer() { try { yield from inner(); } finally { echo "ofin,"; } }
foreach (outer() as $v) { break; }
echo "\n";
`},
}

// vmResumeRecord runs src once per step budget from 1 to the steps the
// unlimited run takes, and once per output write after which the context
// is cancelled, and records how each run ended.
func vmResumeRecord(t *testing.T, name, src string) string {
	t.Helper()
	p := phpProgram(t, src)
	full := p.Run(vmConfig(t, 64))
	if full.End != Completed {
		t.Fatalf("%s: %v %v %q", name, full.End, full.Err, full.Output)
	}
	var b strings.Builder
	line := func(kind string, n int64, res RunResult) {
		fmt.Fprintf(&b, "%s %s %d: end=%v steps=%d exit=%d ret=%v out=%q\n", name, kind, n, res.End, res.Steps, res.ExitCode, res.Return, res.Output)
	}
	line("full", 0, full)
	for limit := int64(1); limit <= full.Steps; limit++ {
		cfg := vmConfig(t, 64)
		cfg.Steps = limit
		line("steps", limit, p.Run(cfg))
	}
	for writes := 1; ; writes++ {
		cfg := vmConfig(t, 64)
		ctx, cancel := context.WithCancel(context.Background())
		w := &vmCancelWriter{after: writes, cancel: cancel}
		cfg.Context, cfg.Output = ctx, w
		res := p.Run(cfg)
		cancel()
		res.Output = []byte(w.out.String())
		line("cancel", int64(writes), res)
		if res.End == Completed {
			break
		}
	}
	return b.String()
}

// vmCancelWriter cancels the run's context once it has taken after writes.
type vmCancelWriter struct {
	after  int
	cancel context.CancelFunc
	out    strings.Builder
}

func (w *vmCancelWriter) Write(p []byte) (int, error) {
	w.out.Write(p)
	if w.after--; w.after == 0 {
		w.cancel()
	}
	return len(p), nil
}

func TestVMGeneratorResumeBudgets(t *testing.T) {
	var got strings.Builder
	for _, p := range vmResumePrograms {
		got.WriteString(vmResumeRecord(t, p.name, p.src))
	}
	path := filepath.Join("testdata", "vm-stage8b-resume.golden")
	if os.Getenv("PHEGO_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotLines, wantLines := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Fatalf("line %d differs from the record made before stage 8B:\n got: %s\nwant: %s", i+1, g, w)
		}
	}
}

// TestVMGeneratorResumeWithoutLiveness runs the resume programs with every
// function past the liveness analysis, as a huge generator function is:
// its registers keep what they hold across yields and resumes, and each
// value is still freed once, when the frame or the generator lets it go.
// The output must be the one of main before stage 8B.
func TestVMGeneratorResumeWithoutLiveness(t *testing.T) {
	var got strings.Builder
	for _, src := range vmResumePrograms {
		p := phpProgram(t, src.src)
		dropLiveness(p)
		res := p.Run(vmConfig(t, 64))
		fmt.Fprintf(&got, "%s: end=%v steps=%d out=%q\n", src.name, res.End, res.Steps, res.Output)
	}
	path := filepath.Join("testdata", "vm-stage8b-noliveness.golden")
	if os.Getenv("PHEGO_UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != string(want) {
		t.Fatalf("output differs from the record made before stage 8B:\n got: %s\nwant: %s", got.String(), want)
	}
}

// TestVMGeneratorThrowInWhileDestructorResumes throws into a generator
// that yields from an Iterator: the Iterator goes first, and its
// destructor throws into another generator, resumed in the destructor's
// own run, before the first exception reaches its generator. Neither
// exception may be lost. The output is PHP 8.5.12's (pinned arm64 image).
func TestVMGeneratorThrowInWhileDestructorResumes(t *testing.T) {
	src := `<?php
class It implements Iterator {
    function current(): mixed { return 1; } function key(): mixed { return 0; } function next(): void {}
    function rewind(): void {} function valid(): bool { return true; }
    function __destruct() { global $other; echo "~It\n"; echo "other: ", $other->throw(new Exception("into other")), "\n"; }
}
function other() { try { yield 1; } catch (Exception $e) { echo "other caught ", $e->getMessage(), "\n"; yield 2; } }
function g() { try { yield from new It; } catch (Exception $e) { echo "g caught ", $e->getMessage(), "\n"; } yield 3; }
$other = other();
$other->current();
$g = g();
echo "g: ", $g->current(), "\n";
echo "after throw: ", $g->throw(new Exception("into g")), "\n";
echo "end\n";
`
	want := "g: 1\nafter throw: ~It\nother: other caught into other\n2\ng caught into g\n3\nend\n"
	res := phpProgram(t, src).Run(vmConfig(t, 64))
	if res.End != Completed || string(res.Output) != want {
		t.Fatalf("%v %v %q, want %q", res.End, res.Err, res.Output, want)
	}
}

// TestVMGeneratorResumeDeep resumes through long chains: each level's
// foreach resumes the generator below it (11,000 levels, below the
// 12,000 nested runs PHP's stack limit stands for), and a recursive yield
// from 5,000 levels deep. Neither may exhaust the Go stack.
func TestVMGeneratorResumeDeep(t *testing.T) {
	src := `<?php
function chain($n) { if ($n == 0) { yield 0; return; } foreach (chain($n - 1) as $v) { yield $v + 1; } }
foreach (chain(11000) as $v) { echo $v, ","; }
function r($n) { if ($n > 0) { yield from r($n - 1); } yield $n; }
$s = 0;
foreach (r(5000) as $v) { $s += $v; }
echo $s, "\n";
`
	p := phpProgram(t, src)
	cfg := vmConfig(t, 64)
	cfg.Depth = 1 << 20
	res := p.Run(cfg)
	if want := "11000,12502500\n"; res.End != Completed || string(res.Output) != want {
		t.Fatalf("%v %v %q, want %q", res.End, res.Err, res.Output, want)
	}
}
