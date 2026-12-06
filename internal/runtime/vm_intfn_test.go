package runtime

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// intPrograms call integer functions (vm_intfn.go) with every kind of
// argument and outcome the plain call has to take over: recursion through
// one and two functions, booleans returned and branched on, a loop inside
// the function, products and sums that overflow into floats (deep inside
// the recursion, on both widths), a modulo by zero and by -1, numeric
// strings, floats, null, bools and arrays as arguments, too few and too
// many arguments, and calls from {main}, from a loop and from a method.
// Which functions are integer functions is checked by TestVMIntFnShapes.
// They run in TestVMIntFnsMatchPlain (through the chain, through the
// quickened instructions alone and plain, under sampled step limits and a
// cancelled context) and in TestVMIntFnLimits, on both widths.
var intPrograms = []struct{ name, src string }{
	{"fib", `<?php function fib($n) { if ($n < 2) { return $n; } return fib($n - 1) + fib($n - 2); }
function run() { $s = 0; for ($i = 0; $i < 12; $i++) { $s = $s + fib($i); echo fib($i), ","; } return $s; }
echo run(), "\n", fib(16), "\n";`},
	{"evenodd", `<?php function ev($n) { if ($n == 0) { return true; } return od($n - 1); }
function od($n) { if ($n == 0) { return false; } return ev($n - 1); }
function both($n) { $a = ev($n); $b = od($n); if ($a) { return 1; } if ($b) { return 2; } return 3; }
for ($i = 0; $i < 9; $i++) { echo ev($i) ? "E" : "O", both($i), " "; } $x = ev(31); echo $x === true ? "T" : "F", $x === 1 ? "i" : "b", "\n";`},
	{"fact", `<?php function fact($n) { if ($n <= 1) { return 1; } return $n * fact($n - 1); }
function sum($n) { if ($n == 0) { return 0; } return $n + sum($n - 1); }
for ($i = 10; $i < 24; $i++) { echo fact($i), " "; } echo "\n", sum(100), " ", sum(250), "\n";
echo fact(25), " ", fact(12), " ", fact(13), "\n";`},
	{"gcd", `<?php function gcd($a, $b) { while ($b != 0) { $t = $b; $b = $a % $b; $a = $t; } return $a; }
function md($a, $b) { return $a % $b; }
function lcmish($a, $b) { $g = gcd($a, $b); if ($g == 0) { return 0; } return $a / $g; }
$o = ""; foreach ([[12, 18], [0, 5], [5, 0], [-12, 18], [7, -1], [PHP_INT_MIN, -1], [2147483647, 46341]] as $p) { $o .= gcd($p[0], $p[1]) . "|" . md($p[0], 7) . " "; }
echo $o, "\n"; echo md(PHP_INT_MIN, -1), md(9, -1), "\n";
try { echo md(5, 0); } catch (DivisionByZeroError $e) { echo "DBZ: ", $e->getMessage(), " ", $e->getLine(), "\n"; }
echo lcmish(12, 18), "\n";`},
	{"args", `<?php function fib($n) { if ($n < 2) { return $n; } return fib($n - 1) + fib($n - 2); }
function add($a, $b) { return $a + $b; }
foreach (["10", "7", 2.5, -0.0, null, true, false, "x"] as $v) { try { echo fib($v), ","; } catch (TypeError $e) { echo "TE,"; } }
echo "\n", add(1, 2, 3), "\n";
try { echo add(1); } catch (ArgumentCountError $e) { echo "ACE ", $e->getLine(), "\n"; }
try { echo fib([1]); } catch (TypeError $e) { echo "TE ", $e->getMessage(), "\n"; }
echo add(PHP_INT_MAX, 1), " ", add(PHP_INT_MIN, -1), " ", add(2147483647, 1), " ", add(-2147483648, -1), "\n";`},
	{"mixed", `<?php function bits($a, $b) { $c = $a & $b; $d = $a | $b; return ($c ^ $d) - ($a * 3) % 7; }
function cmp($a, $b) { if ($a < $b) { return -1; } if ($a === $b) { return 0; } return 1; }
function ne($a, $b) { return $a != $b; }
function un($a, $b) { $n = !$b; return -$a + ~$b + +$a - ($n ? 1 : 0); }
function down($n) { $s = 0; $i = $n; while ($i > 0) { $s = $s + bits($i, $s); $i = $i - 1; } return $s; }
class K { function m($n) { return down($n) + cmp($n, 3); } static function s($n) { return static::class . down($n); } }
class L extends K {}
$k = new K; echo $k->m(9), " ", K::s(5), " ", L::s(6), " ", ne(3, 4) ? "y" : "n", ne(4, 4) ? "y" : "n", un(5, 0), un(PHP_INT_MIN, 3), un(-2147483648, 1), un(-2147483647, 0), "\n";
$s = 0; for ($i = -20; $i < 20; $i++) { $s = $s + bits($i, $i * 1000003) + cmp($i, 0); } echo $s, "\n";
echo bits(2147483647, 65536) * 65536, " ", down(40), "\n";`},
	{"neg", `<?php function neg($a) { return -$a; }
echo neg(5), " ", neg(-7), " ", neg(0), "\n"; foreach ([neg(PHP_INT_MIN), neg(-2147483648), neg(-2147483647), neg(PHP_INT_MAX)] as $v) { echo $v, " "; } echo neg(PHP_INT_MIN) === -PHP_INT_MIN ? "f" : "i", neg(-PHP_INT_MAX) === PHP_INT_MAX ? "i" : "f", "\n";`},
	{"boolret", `<?php function lt($a, $b) { return $a < $b; } function mb($a) { $x = 1; if ($a > 0) { $x = $a > 2; } return $x; }
foreach ([lt(1, 2), lt(3, 2), lt(2, 2), mb(0), mb(1), mb(5)] as $v) { echo $v === true ? "T" : ($v === false ? "F" : "i" . $v), " "; } $r = lt(1, 2); echo $r === true ? "T" : "i", lt(5, 1) === false ? "F" : "i", "\n";`},
	{"argc", `<?php function three($a, $b, $c) { return $a + $b + $c; } function add($a, $b) { return $a + $b; }
echo three(1, 2, 3), " "; try { echo add(5); } catch (ArgumentCountError $e) { echo "ACE ", $e->getLine(), " "; }
echo three(4, 5, 6), " ", add(1, 2, 3), " "; try { echo three(7, 8); } catch (ArgumentCountError $e) { echo "ACE ", $e->getLine(), "\n"; }`},
	{"bigmul", `<?php function big($a) { return $a * 65536; } function deep($n, $a) { if ($n == 0) { return big($a); } return deep($n - 1, $a) + 1; }
for ($i = 30000; $i < 34000; $i += 500) { echo big($i), " ", deep(20, $i), "\n"; }`},
}

// intNotPrograms hold functions that must stay plain calls: a variable
// that may be unwritten, a static variable, output, a default, a float
// constant, a string, a by-reference parameter, a global, a call of a
// plain function, a variable that holds an integer or a boolean.
var intNotPrograms = `<?php function u($a) { if ($a > 0) { $x = 1; } return $x + $a; }
function st($a) { static $n = 0; $n = $n + $a; return $n; }
function ec($a) { echo $a; return $a; }
function df($a, $b = 2) { return $a + $b; }
function fl($a) { return $a + 0.5; }
function rf(&$a) { return $a + 1; }
function gl($a) { global $g; return $a + $g; }
function ca($a) { return ec($a) + 1; }
function ok($a) { return $a + 1; }
function mb($a) { $x = 1; if ($a > 0) { $x = $a > 2; } return $x; }
$g = 2; $z = 1; echo u(1), st(1), st(2), ec(5), df(1), fl(1), rf($z), gl(1), ca(1), ok(1), mb(5), "\n";`

// intVariant is a copy of p whose integer functions run one instruction
// at a time (unfused), or fused without skipping prologues.
func intVariant(p *Program, unfused bool) *Program {
	if p.intFns == nil {
		return p
	}
	q := *p
	q.intFns = make([]*intFn, len(p.intFns))
	for i, t := range p.intFns {
		if t != nil {
			c := *t
			c.argSlot, c.proN, c.tab, c.fast = nil, 0, nil, c.code
			q.intFns[i] = &c
		}
	}
	if !unfused {
		for i, t := range q.intFns {
			if t != nil {
				intFuse(&q.funcs[i], t, q.intFns)
			}
		}
	}
	return &q
}

// fusedOps counts the operations of each code in p's integer functions,
// and the fused calls that skip a prologue.
func fusedOps(p *Program) (map[uint8]int, int) {
	n, skips := map[uint8]int{}, 0
	for _, t := range p.intFns {
		if t == nil {
			continue
		}
		for _, op := range t.fast {
			if op.n > 1 {
				n[op.code]++
				if op.flags&fSkip != 0 {
					skips++
				}
			}
		}
	}
	return n, skips
}

// TestVMIntFnFused checks that the test programs exercise every fused
// operation, the prologue skip, and the variants with none of them.
func TestVMIntFnFused(t *testing.T) {
	all, skips := map[uint8]int{}, 0
	for _, pr := range intPrograms {
		n, k := fusedOps(phpProgramWidth(t, pr.src, 64))
		for c, m := range n {
			all[c] += m
		}
		skips += k
	}
	for _, c := range []uint8{iFBin, iFBr, iFRet, iFLRet, iFCall, iFBinCall, iFPro} {
		if all[c] == 0 {
			t.Errorf("no fused operation %d", c)
		}
	}
	if skips == 0 {
		t.Error("no fused call skips a prologue")
	}
	p := phpProgramWidth(t, intPrograms[0].src, 64)
	if n, k := fusedOps(intVariant(p, true)); len(n) != 0 || k != 0 {
		t.Errorf("unfused variant has %v, %d skips", n, k)
	}
	if n, k := fusedOps(intVariant(p, false)); k != 0 || n[iFBinCall] == 0 {
		t.Errorf("fused variant without skips has %v, %d skips", n, k)
	}
}

func intFnNames(p *Program) map[string]bool {
	names := map[string]bool{}
	for i, f := range p.intFns {
		if f != nil {
			names[p.funcs[i].name] = true
		}
	}
	return names
}

// TestVMIntFnShapes checks which functions intFnsOf takes, so that the
// programs exercise what their comments say.
func TestVMIntFnShapes(t *testing.T) {
	got := map[string]bool{}
	for _, p := range intPrograms {
		for n := range intFnNames(phpProgramWidth(t, p.src, 64)) {
			got[n] = true
		}
	}
	for _, name := range []string{"fib", "ev", "od", "both", "fact", "sum", "gcd", "md", "add", "bits", "cmp", "ne", "un", "down", "big", "deep", "neg", "lt", "three"} {
		if !got[name] {
			t.Errorf("%s is not an integer function", name)
		}
	}
	// lcmish divides; m and s are methods; mb mixes types.
	for _, name := range []string{"lcmish", "m", "s", "mb"} {
		if got[name] {
			t.Errorf("%s is an integer function", name)
		}
	}
	not := intFnNames(phpProgramWidth(t, intNotPrograms, 64))
	for _, name := range []string{"u", "st", "ec", "df", "fl", "rf", "gl", "ca", "mb"} {
		if not[name] {
			t.Errorf("%s is an integer function", name)
		}
	}
	if !not["ok"] {
		t.Error("ok is not an integer function")
	}
}

// TestVMIntFnsMatchPlain runs the integer-function programs three ways
// under sampled step limits and a cancelled context, on both widths, and
// checks that runInt both completed and refused calls in them.
func TestVMIntFnsMatchPlain(t *testing.T) {
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	progs := append(append([]struct{ name, src string }{}, intPrograms...), struct{ name, src string }{"not", intNotPrograms})
	for _, pr := range progs {
		for _, width := range []int{64, 32} {
			t.Run(fmt.Sprintf("%s_%d", pr.name, width), func(t *testing.T) {
				quick := phpProgramWidth(t, pr.src, width)
				if quick.intFns == nil {
					t.Fatal("no integer function in the program")
				}
				plain := unquickened(quick)
				variants := []*Program{quick, unchained(quick), intVariant(quick, true), intVariant(quick, false)}
				full := plain.Run(vmConfig(t, width))
				taken, refused := 0, 0
				intTaken, intRefused = func() { taken++ }, func() { refused++ }
				got := quick.Run(vmConfig(t, width))
				intTaken, intRefused = nil, nil
				if show(got) != show(full) {
					t.Fatalf("unlimited run differs\nchain: %s\nplain: %s", show(got), show(full))
				}
				if taken == 0 && pr.name != "not" {
					t.Fatal("no call ran through runInt")
				}
				switch pr.name {
				case "fact", "args", "gcd", "bigmul":
					if refused == 0 && (pr.name != "bigmul" || width == 32) {
						t.Fatal("no call was refused")
					}
				}
				for i, v := range variants[1:] {
					if got := v.Run(vmConfig(t, width)); show(got) != show(full) {
						t.Fatalf("unlimited run differs (%d)\ngot:   %s\nplain: %s", i+1, show(got), show(full))
					}
				}
				limits := int(full.Steps) + 2
				stride := 1
				if limits > 1500 {
					stride = limits/1500 + 1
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

// TestVMIntFnStepsEvery runs fib under every step limit, across the run's
// polls: each limit must stop at the same step and output as plain.
func TestVMIntFnStepsEvery(t *testing.T) {
	src := `<?php function fib($n) { if ($n < 2) { return $n; } return fib($n - 1) + fib($n - 2); } echo fib(11), "\n", fib(3);`
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	for _, width := range []int{64, 32} {
		quick := phpProgramWidth(t, src, width)
		plain := unquickened(quick)
		full := plain.Run(vmConfig(t, width))
		for limit := 1; limit <= int(full.Steps)+2; limit++ {
			b := vmConfig(t, width)
			b.Steps = int64(limit)
			want := show(plain.Run(b))
			for i, v := range []*Program{quick, intVariant(quick, true), intVariant(quick, false)} {
				a := vmConfig(t, width)
				a.Steps = int64(limit)
				if got := show(v.Run(a)); got != want {
					t.Fatalf("width %d step limit %d (%d)\ngot:   %s\nplain: %s", width, limit, i, got, want)
				}
			}
		}
	}
}

// TestVMIntFnLimits runs recursive integer functions under a sweep of
// frames and calls limits: the call that passes a limit must fail at the
// same instruction and step, with the same message, as the plain call
// (REQ-026).
func TestVMIntFnLimits(t *testing.T) {
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	for _, src := range []string{intPrograms[0].src, intPrograms[1].src, intPrograms[2].src} {
		for _, width := range []int{64, 32} {
			quick := phpProgramWidth(t, src, width)
			plain := unquickened(quick)
			for depth := 1; depth <= 40; depth += 3 {
				for calls := 1; calls <= 3000; calls += 97 {
					b := vmConfig(t, width)
					b.Depth, b.Callbacks = depth, calls
					want := show(plain.Run(b))
					for i, v := range []*Program{quick, unchained(quick), intVariant(quick, true), intVariant(quick, false)} {
						a := vmConfig(t, width)
						a.Depth, a.Callbacks = depth, calls
						if got := show(v.Run(a)); got != want {
							t.Fatalf("width %d depth %d calls %d differ (%d)\ngot:   %s\nplain: %s", width, depth, calls, i, got, want)
						}
					}
				}
			}
		}
	}
}

// TestVMIntFnCancelledMidRun cancels from inside each write: the call
// after the write must see the cancellation at the same step as the plain
// call, and one made while runInt runs no later than the plain call.
func TestVMIntFnCancelledMidRun(t *testing.T) {
	src := `<?php function fib($n) { if ($n < 2) { return $n; } return fib($n - 1) + fib($n - 2); } for ($k = 0; $k < 30; $k++) { echo fib($k % 9), ","; } echo fib(10);`
	if phpProgram(t, src).intFns == nil {
		t.Fatal("no integer function")
	}
	cancelledMidRun(t, src)
}

// TestVMIntFnTurnedOff checks that a run stops trying a function that
// refuses intStreak times in a row, and that the next run tries again.
func TestVMIntFnTurnedOff(t *testing.T) {
	src := `<?php function fact($n) { if ($n <= 1) { return 1; } return $n * fact($n - 1); } for ($i = 0; $i < 30; $i++) { $r = fact(30); } echo $r, "\n";`
	p := phpProgramWidth(t, src, 64)
	for run := 0; run < 2; run++ {
		refused := 0
		intRefused = func() { refused++ }
		r := p.Run(vmConfig(t, 64))
		intRefused = nil
		if r.Err != nil || string(r.Output) != "2.6525285981219E+32\n" {
			t.Fatalf("run %d: %v %q", run, r.Err, r.Output)
		}
		if refused != intStreak {
			t.Fatalf("run %d: %d refusals, want %d", run, refused, intStreak)
		}
	}
}

// TestVMIntFnWorkload checks that every call of the recursion workload
// runs through runInt.
func TestVMIntFnWorkload(t *testing.T) {
	for _, w := range loadVMWorkloads(t) {
		if w.Name != "recursion" {
			continue
		}
		src, err := os.ReadFile(filepath.Join("testdata", "vmbench", w.File))
		if err != nil {
			t.Fatal(err)
		}
		p := phpProgram(t, string(src))
		taken, refused := 0, 0
		intTaken, intRefused = func() { taken++ }, func() { refused++ }
		r := p.Run(vmConfig(t, 64))
		intTaken, intRefused = nil, nil
		if r.End != Completed || r.Return != any(w.Want) || taken != 1 || refused != 0 {
			t.Fatalf("%v %v taken %d refused %d", r.End, r.Return, taken, refused)
		}
	}
}

// TestVMIntFnCallGuards runs callInt by itself on a Call of add under each
// condition that has to send the call down the plain path: each refusal
// must leave the caller's registers, the pending arguments, the steps and
// the calls count as they were. Some of them (a destination holding an
// array, a stop, a pending call) are not reachable from a PHP program at a
// Call of an integer function, so they are checked here.
func TestVMIntFnCallGuards(t *testing.T) {
	p := phpProgramWidth(t, `<?php function add($a, $b) { return $a + $b; } echo add(40, 2);`, 64)
	var fn *intFn
	for _, f := range p.intFns {
		if f != nil && f.params == 2 {
			fn = f
		}
	}
	if fn == nil {
		t.Fatal("add is not an integer function")
	}
	h, err := newHeap(64)
	if err != nil {
		t.Fatal(err)
	}
	caller := &p.funcs[p.entry]
	closed := make(chan struct{})
	close(closed)
	arr := value{kind: valueArray, array: &phpArray{}}
	const dst = 0
	cases := []struct {
		name string
		ok   bool
		argc int
		set  func(s *vmState, f *vmFrame)
	}{
		{"plain", true, 2, func(*vmState, *vmFrame) {}},
		{"too few", false, 1, func(*vmState, *vmFrame) {}},
		{"too many", false, 3, func(*vmState, *vmFrame) {}},
		{"cancelled", false, 2, func(s *vmState, _ *vmFrame) { s.done = closed }},
		{"stopped", false, 2, func(s *vmState, _ *vmFrame) { s.x.stop = completion{kind: endCancel} }},
		{"entering", false, 2, func(s *vmState, _ *vmFrame) { s.entering = &vmCallInfo{} }},
		{"into", false, 2, func(s *vmState, _ *vmFrame) { s.into.internal = true }},
		{"depth", false, 2, func(s *vmState, _ *vmFrame) { s.x.limits.depth = 1 }},
		{"depth ok", true, 2, func(s *vmState, _ *vmFrame) { s.x.limits.depth = 2 }},
		{"calls", false, 2, func(s *vmState, _ *vmFrame) { s.x.calls = s.x.limits.callbacks }},
		{"pending", false, 2, func(s *vmState, _ *vmFrame) { s.calls = []vmPendingCall{{depth: 2}} }},
		{"dest", false, 2, func(_ *vmState, f *vmFrame) { f.regs[dst] = arr }},
		{"string", false, 2, func(s *vmState, _ *vmFrame) { s.args[0] = stringValue("40") }},
		{"float", false, 2, func(s *vmState, _ *vmFrame) { s.args[1] = value{kind: valueFloat, floating: 2} }},
		{"overflow", false, 2, func(s *vmState, _ *vmFrame) { s.args[0] = value{kind: valueInt, integer: 1<<63 - 1} }},
		{"steps", false, 2, func(s *vmState, _ *vmFrame) { s.limit, s.next = s.steps, s.steps+1 }},
		{"turned off", false, 2, func(s *vmState, _ *vmFrame) {
			s.intMiss = make([]uint8, len(p.intFns))
			s.intMiss[fn.index] = intStreak
		}},
	}
	for _, c := range cases {
		win := make([]value, caller.nvals+caller.locals)
		f := &vmFrame{fn: caller, regs: win[:caller.nvals], locals: win[caller.nvals:]}
		x := &execution{frames: make([]executionFrame, 1), limits: executionLimits{depth: 10, callbacks: 100, output: 1}}
		s := &vmState{prog: p, x: x, h: h, frames: []*vmFrame{f}, limit: 1 << 40, next: 1 << 40}
		for i := 0; i < c.argc; i++ {
			s.args = append(s.args, value{kind: valueInt, integer: []int64{40, 2, 7}[i]})
		}
		c.set(s, f)
		in := &vmInstr{op: bytecode.OpCall, a: dst, b: uint32(fn.index), c: uint32(c.argc)}
		before := append([]value(nil), win...)
		args := append([]value(nil), s.args...)
		calls, steps := x.calls, s.steps
		if got := s.callInt(fn, f, in); got != c.ok {
			t.Fatalf("%s: callInt %v, want %v", c.name, got, c.ok)
		}
		if !c.ok {
			for i := range win {
				if win[i] != before[i] {
					t.Fatalf("%s: refused call changed register %d", c.name, i)
				}
			}
			if len(s.args) != len(args) || x.calls != calls || s.steps != steps {
				t.Fatalf("%s: refused call changed the state", c.name)
			}
			for i := range args {
				if s.args[i] != args[i] {
					t.Fatalf("%s: refused call changed argument %d", c.name, i)
				}
			}
			continue
		}
		if len(s.args) != 0 || x.calls != calls+1 || s.steps <= steps {
			t.Fatalf("%s: args %d calls %d steps %d", c.name, len(s.args), x.calls, s.steps)
		}
		if want := (value{kind: valueInt, integer: 42}); f.regs[dst] != want {
			t.Fatalf("%s: result %+v", c.name, f.regs[dst])
		}
	}
}

// TestVMIntFnStepLimitEndsLoop runs an integer function that never returns
// under a step limit and no context: runInt has to refuse when the steps
// pass the limit, so that the run ends at the limit as the plain run does
// instead of looping on.
func TestVMIntFnStepLimitEndsLoop(t *testing.T) {
	src := `<?php function spin($n) { $i = 0; while ($i >= 0) { $i = $i + 0; } return $i; } echo spin(1);`
	if !intFnNames(phpProgramWidth(t, src, 64))["spin"] {
		t.Fatal("spin is not an integer function")
	}
	for _, width := range []int{64, 32} {
		quick := phpProgramWidth(t, src, width)
		for _, limit := range []int64{1, 7, 100, 5000, 300000} {
			run := func(p *Program) string {
				cfg := vmConfig(t, width)
				cfg.Steps = limit
				done := make(chan RunResult, 1)
				go func() { done <- p.Run(cfg) }()
				select {
				case r := <-done:
					return fmt.Sprintf("end=%v steps=%d err=%v out=%q", r.End, r.Steps, r.Err, r.Output)
				case <-time.After(20 * time.Second):
					t.Fatalf("width %d limit %d: the run did not stop", width, limit)
					return ""
				}
			}
			want := run(unquickened(quick))
			if !strings.Contains(want, "steps="+fmt.Sprint(limit)) {
				t.Fatalf("plain run: %s", want)
			}
			for i, v := range []*Program{quick, intVariant(quick, true), intVariant(quick, false)} {
				if got := run(v); got != want {
					t.Fatalf("width %d limit %d (%d)\ngot:   %s\nplain: %s", width, limit, i, got, want)
				}
			}
		}
	}
}

// TestVMIntFnNestedRefusalsBounded runs a recursion whose every level
// calls an integer function that completes (resetting the refusal streak)
// and recurses into a call tree that overflows at the bottom. Each level
// refuses after running its whole subtree, and the plain path's next level
// tries again: without the waste budget the work grew with the square of
// the depth (1,001 refusals here). The output must still be the plain
// one.
func TestVMIntFnNestedRefusalsBounded(t *testing.T) {
	src := `<?php function w($k) { $s = 0; while ($k > 0) { $s = $s + 1; $k = $k - 1; } return $s; }
function f($n, $m) { if ($n == 0) { return $m * $m; } $a = f(0, 1); $b = w(1000); return f($n - 1, $m) + $a + $b; }
echo f(1000, 4000000000), "\n";`
	p := phpProgramWidth(t, src, 64)
	if !intFnNames(p)["f"] || !intFnNames(p)["w"] {
		t.Fatal("f and w are not integer functions")
	}
	cfg := func() RunConfig {
		c := vmConfig(t, 64)
		c.Depth = 4000
		return c
	}
	want := unquickened(p).Run(cfg())
	refused := 0
	intRefused = func() { refused++ }
	got := p.Run(cfg())
	intRefused = nil
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d err=%v out=%q", r.End, r.Steps, r.Err, r.Output)
	}
	if show(got) != show(want) {
		t.Fatalf("got   %s\nplain %s", show(got), show(want))
	}
	if refused > 50 {
		t.Fatalf("%d refusals: refused call trees still re-run at every level", refused)
	}
}

// TestVMIntFnAnalysisLinear analyses a chain of 3,000 functions, each
// calling the next: the return types settle one link per pass of a
// round-based fixed point (about n*n/2 analyses), and must settle in a
// bounded number of analyses per function with the worklist.
func TestVMIntFnAnalysisLinear(t *testing.T) {
	const n = 3000
	var b strings.Builder
	b.WriteString("<?php ")
	for i := 0; i < n-1; i++ {
		fmt.Fprintf(&b, "function f%d($n) { return f%d($n) + 1; }\n", i, i+1)
	}
	fmt.Fprintf(&b, "function f%d($n) { return $n; }\necho f0(1);", n-1)
	analyses := 0
	intAnalyzed = func() { analyses++ }
	p := phpProgramWidth(t, b.String(), 64)
	intAnalyzed = nil
	if len(intFnNames(p)) != n {
		t.Fatalf("%d integer functions, want %d", len(intFnNames(p)), n)
	}
	if analyses > 4*n {
		t.Fatalf("%d analyses for %d functions", analyses, n)
	}
}

// TestVMIntFnNotMethods checks that a method, which the analysis cannot
// see as such before the classes are decoded, is no integer function.
func TestVMIntFnNotMethods(t *testing.T) {
	src := `<?php class K { static function si($n) { return $n + 1; } function mi($n) { return $n * 2; } } function ok($n) { return $n - 1; } echo K::si(1), (new K)->mi(2), ok(3);`
	got := intFnNames(phpProgramWidth(t, src, 64))
	if got["si"] || got["mi"] || !got["ok"] {
		t.Fatalf("integer functions %v", got)
	}
}
