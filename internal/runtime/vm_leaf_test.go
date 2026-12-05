package runtime

import (
	"context"
	"fmt"
	"testing"
)

// leafPrograms call leaf functions from loops that stay in the fast chain
// (fCall, vm_leaf.go), with every kind of argument the plain call has to
// take over: numbers on the edges of overflow and of the 32-bit range,
// floats, numeric and other strings, null, bools, undefined variables,
// references, arrays and objects, a division by zero inside the leaf, a
// wrong number of arguments, and static:: around the call. pass returns
// an argument its operations never read, so that the argument checks of
// fastCallLeaf, not a failing operation, have to refuse an undefined,
// array, object or reference argument. Which functions are leaves is
// checked by TestVMLeafShapes. They run in
// TestVMLeafCallsMatchPlain (through the chain, through the quickened
// instructions alone and plain) and in TestVMLeafCallLimits, on both
// widths.
var leafPrograms = []struct{ name, src string }{
	{"leafcalls", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif (is_int_($v)) { echo "i", $v; } else { echo "?", $v; } echo " "; }
function is_int_($v) { return $v === (int)$v && !($v === (float)$v); }
function add($a, $b) { return $a + $b; }
function sub3($a, $b, $c) { return $a - $b - $c; }
function mix($a, $b) { return $a * $b + 1.5; }
function lt($a, $b) { return $a < $b; }
function same($a, $b) { return $a === $b; }
function md($a, $b) { return $a % $b; }
function bits($a, $b) { return ($a & $b) | ($a ^ $b); }
function viaLocal($a, $b) { $c = $a + $b; return $c; }
function back($a, $b) { $t = $a + $b; return $a; }
function twice($a) { return $a * 2; }
function dflt($a, $b = 1) { return $a + $b; }
class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, " "; } }
class A { static function m($n) { $s = 0; for ($i = 0; $i < $n; $i++) { $s = add($s, $i); } return static::class . $s; } }
class B extends A {}
function run() { $s = 0; $t = 0.5; $c = 0;
for ($i = 0; $i < 6; $i++) { $s = add($s, $i); $t = mix($i, $t); $u = lt($i, $s); $v = same($s, $i); $w = sub3($s, $i, $t); $x = bits($i, $s); $j = $i + 1; $y = md($s, $j); $z = twice($y); $c = viaLocal($c, $i); }
$c = dflt($c); d($s); d($t); d($u); d($v); d($w); d($x); d($y); d($z); d($c); echo "\n";
$vals = [0, 1, -1, 7, 9223372036854775807, -9223372036854775807, 2147483647, -2147483648, 1.5, -0.0, "5", "abc", "1e3", null, true, false, [1], new D(1)];
$n = count_($vals); $o = []; $m = 0; for ($i = 0; $i < $n; $i++) { for ($j = 0; $j < $n; $j++) { $a = $vals[$i]; $b = $vals[$j];
try { $r = add($a, $b); $o[$m] = $r; $m++; $r = lt($a, $b); $o[$m] = $r; $m++; $r = md($a, $b); $o[$m] = $r; $m++; } catch (TypeError $e) { $o[$m] = "TE"; $m++; } catch (ArithmeticError $e) { $o[$m] = "AE"; $m++; } } }
foreach ($o as $r) { d($r); } echo "\n";
$k = 3; $r = add($k, $undef); d($r); $ref = 4; $rr = &$ref; for ($i = 0; $i < 3; $i++) { $q = add($rr, $i); d($q); } $q = back($k, $i); d($q); try { $q = back("str", $i); d($q); } catch (TypeError $e) { echo $e->getMessage(), " ", $e->getLine(), "\n"; }
$q = 0; for ($i = 0; $i < 3; $i++) { $q = add($q, $i); $q = add($q, $i, $i); $q = twice($q); } d($q);
echo B::m(4), " ", A::m(3), "\n"; $vals = null; echo "end\n"; }
function count_($a) { $n = 0; foreach ($a as $v) { $n++; } return $n; }
run();`},
}

// leafPassPrograms call pass, which returns its third argument through a
// Load without reading it: only the argument checks can refuse the call.
var leafPassPrograms = []struct{ name, src string }{
	{"passundef", `<?php function pass($a, $b, $c) { $a < $b; return $c; } function run() { $o = []; for ($i = 0; $i < 3; $i++) { $r = pass($i, $i, $u); $o[$i] = $r; } foreach ($o as $v) { echo $v === null ? "N" : "?"; } echo "\n"; } run();`},
	{"passarray", `<?php function pass($a, $b, $c) { $a < $b; return $c; } function run() { $arr = [1, 2]; $o = []; for ($i = 0; $i < 3; $i++) { $r = pass($i, $i, $arr); $o[$i] = $r; } $arr[] = 3; echo $o[0][1], $arr[2]; $o[1][] = 7; echo $arr[1], $o[1][2], $o[0][1], "\n"; } run();`},
	{"passobject", `<?php class D { function __destruct() { echo "~"; } } function pass($a, $b, $c) { $a < $b; return $c; } function run() { $d = new D; $o = []; for ($i = 0; $i < 3; $i++) { $r = pass($i, $i, $d); $o[$i] = $r; } $d = null; echo "a"; $r = null; echo "b"; $o = null; echo "c\n"; } run();`},
	{"passref", `<?php function pass($a, $b, $c) { $a < $b; return $c; } function run() { $x = 5; $rr = &$x; $o = []; for ($i = 0; $i < 3; $i++) { $r = pass($i, $i, $rr); $o[$i] = $r; } $rr = 9; echo $o[0], $o[2], $x, "\n"; } run();`},
	{"passscalar", `<?php function pass($a, $b, $c) { $a < $b; return $c; } function run() { $vals = [1, 2.5, "s", "7", null, true, false]; $o = []; for ($i = 0; $i < 7; $i++) { $v = $vals[$i]; $r = pass($i, $i, $v); $o[$i] = $r; } foreach ($o as $v) { if ($v === null) { echo "N"; } elseif ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } else { echo $v; } echo ","; } echo "\n"; } run();`},
}

// leafRefusedPrograms call leaves the chain cannot call: on every round
// (refusedall, which turns the fCall off for the rest of the run) and on
// one round in 400, further apart than leafGap steps (refusedrare, which
// keeps it on).
var leafRefusedPrograms = []struct{ name, src string }{
	{"refusedall", `<?php function lt($a, $b) { return $a < $b; } function run() { $x = "apple"; $y = "banana"; $c = 0; for ($i = 0; $i < 300; $i++) { $r = lt($x, $y); $c = $c + $i; } echo $c, " ", $r ? "T" : "F", "\n"; $y = 5; for ($i = 0; $i < 5; $i++) { $r = lt($i, $y); $c = $c + $i; } echo $c, $r ? "T" : "F", "\n"; } run(); run();`},
	{"refusedrare", `<?php function add($a, $b) { return $a + $b; } function run() { $vals = []; for ($i = 0; $i < 4000; $i++) { $vals[$i] = 1; } for ($i = 0; $i < 4000; $i = $i + 400) { $vals[$i] = "1"; } $s = 0; for ($i = 0; $i < 4000; $i++) { $v = $vals[$i]; $s = add($s, $v); } echo $s, "\n"; } run();`},
}

var leafSampledPrograms = []struct{ name, src string }{
	{"leafedges", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function add($a, $b) { return $a + $b; } function sub($a, $b) { return $a - $b; } function mul($a, $b) { return $a * $b; } function md($a, $b) { return $a % $b; }
function cmp($a, $b) { return $a <= $b; } function ne($a, $b) { return $a != $b; } function ni($a, $b) { return $a !== $b; } function xr($a, $b) { return $a ^ $b; }
function run() { $vals = [0, 1, -1, 2, 3, 46341, -46341, 2147483647, -2147483647, -2147483648, 3037000499, 4611686018427387904, 9223372036854775807, -9223372036854775807, 0.5, -0.0, 1e308, 9007199254740993]; $o = []; $m = 0; $c = 0;
foreach ($vals as $a) { foreach ($vals as $b) { $r = add($a, $b); $o[$m] = $r; $m++; $r = sub($a, $b); $o[$m] = $r; $m++; $r = mul($a, $b); $o[$m] = $r; $m++; $r = cmp($a, $b); $o[$m] = $r; $m++; $r = ne($a, $b); $o[$m] = $r; $m++; $r = ni($a, $b); $o[$m] = $r; $m++; $r = xr($a, $a); $o[$m] = $r; $m++; $c = add($c, $m); } }
$ints = [1, -1, 2, 3, 46341, -46341, 2147483647, -2147483648, 9223372036854775807, -9223372036854775807]; foreach ($vals as $a) { foreach ($ints as $b) { $r = md($a, $b); $o[$m] = $r; $m++; } }
foreach ($o as $v) { d($v); } d($c); $n = -9223372036854775807 - 1; $one = -1; $r = md($n, $one); d($r); $r = mul($n, $one); d($r); }
run();`},
}

// leafLoop is a loop that calls a leaf on every round and nothing else.
const leafLoop = `<?php function add($a, $b) { return $a + $b; } function run() { $s = 0; for ($i = 0; $i < 200; $i++) { $s = add($s, $i); } return $s; } echo run();`

// TestVMLeafCallsMatchPlain runs the leaf programs three ways under every
// step limit (700 sampled limits for the long ones) and a cancelled
// context, as
// TestVMQuickenedMatchesPlain does, and checks that their loops do call
// through fCall.
func TestVMLeafCallsMatchPlain(t *testing.T) {
	type prog struct {
		name, src string
		every     bool
		width     int
	}
	var progs []prog
	progs = append(progs, prog{"loop", leafLoop, true, 64}, prog{"loop_32", leafLoop, true, 32})
	for _, p := range append(append([]struct{ name, src string }{}, leafPrograms...), leafPassPrograms...) {
		progs = append(progs, prog{p.name, p.src, false, 64}, prog{p.name + "_32", p.src, false, 32})
	}
	for _, p := range append(append([]struct{ name, src string }{}, leafSampledPrograms...), leafRefusedPrograms...) {
		progs = append(progs, prog{p.name, p.src, false, 64}, prog{p.name + "_32", p.src, false, 32})
	}
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	for _, pr := range progs {
		t.Run(pr.name, func(t *testing.T) {
			quick := phpProgramWidth(t, pr.src, pr.width)
			if leafCalls(quick) == 0 {
				t.Fatal("no fCall in the program")
			}
			plain := unquickened(quick)
			variants := []*Program{quick, unchained(quick)}
			full := plain.Run(vmConfig(t, pr.width))
			leaves := 0
			leafDeclined = func() { leaves++ }
			got := quick.Run(vmConfig(t, pr.width))
			leafDeclined = nil
			if show(got) != show(full) {
				t.Fatalf("unlimited run differs\nchain: %s\nplain: %s", show(got), show(full))
			}
			// leafcalls passes strings, null, bools, arrays, objects and
			// references to leaves inside the chain: the plain path must
			// have been taken there.
			if (pr.name == "leafcalls" || pr.name == "passundef" || pr.name == "passarray" || pr.name == "passobject" || pr.name == "passref") && leaves == 0 {
				t.Fatal("no leaf call took the plain path")
			}
			if got := variants[1].Run(vmConfig(t, pr.width)); show(got) != show(full) {
				t.Fatalf("unlimited run differs\nquick: %s\nplain: %s", show(got), show(full))
			}
			limits := int(full.Steps) + 2
			stride := 1
			if !pr.every && limits > 700 {
				stride = limits/700 + 1
			}
			for limit := 1; limit <= limits; limit += stride {
				b := vmConfig(t, pr.width)
				b.Steps = int64(limit)
				want := show(plain.Run(b))
				for i, v := range variants {
					a := vmConfig(t, pr.width)
					a.Steps = int64(limit)
					if got := show(v.Run(a)); got != want {
						t.Fatalf("step limit %d differs (%d)\ngot:   %s\nplain: %s", limit, i, got, want)
					}
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			b := vmConfig(t, pr.width)
			b.Context = ctx
			want := show(plain.Run(b))
			for i, v := range variants {
				a := vmConfig(t, pr.width)
				a.Context = ctx
				if got := show(v.Run(a)); got != want {
					t.Fatalf("cancelled run differs (%d)\ngot:   %s\nplain: %s", i, got, want)
				}
			}
		})
	}
}

// leafCalls counts the fCall operations of p.
func leafCalls(p *Program) int {
	n := 0
	for i := range p.funcs {
		for _, op := range p.funcs[i].fast {
			if op.code == fCall {
				n++
			}
		}
	}
	return n
}

// TestVMLeafCallsTaken checks that a loop of leaf calls makes every call
// through fCall: the chain is entered, and no fCall takes the plain path,
// so the round that goes through it ran it (REQ-001).
func TestVMLeafCallsTaken(t *testing.T) {
	declined, leaves := 0, 0
	fastDeclined = func() { declined++ }
	leafDeclined = func() { leaves++ }
	defer func() { fastDeclined, leafDeclined = nil, nil }()
	p := phpProgramWidth(t, leafLoop, 64)
	if chainEntries(p) == 0 || leafCalls(p) != 1 {
		t.Fatalf("%d chain entries, %d fCalls", chainEntries(p), leafCalls(p))
	}
	r := p.Run(vmConfig(t, 64))
	if r.Err != nil || string(r.Output) != "19900" {
		t.Fatalf("%v %q", r.Err, r.Output)
	}
	if declined != 0 || leaves != 0 {
		t.Fatalf("%d chain entries and %d leaf calls declined", declined, leaves)
	}
}

// TestVMLeafCallsTurnedOff checks that a run turns off an fCall its loop
// refuses round after round, after leafStreak refusals, so that the loop
// runs as before batch four; that one refused only now and then stays on;
// and that each run starts again with every fCall on.
func TestVMLeafCallsTurnedOff(t *testing.T) {
	declined, off := 0, 0
	leafDeclined = func() { declined++ }
	leafTurnedOff = func() { off++ }
	defer func() { leafDeclined, leafTurnedOff = nil, nil }()
	all := phpProgramWidth(t, leafRefusedPrograms[0].src, 64)
	if leafCalls(all) == 0 {
		t.Fatal("no fCall in refusedall")
	}
	for run := 0; run < 2; run++ {
		declined, off = 0, 0
		r := all.Run(vmConfig(t, 64))
		if r.Err != nil || string(r.Output) != "44850 T\n44860T\n44850 T\n44860T\n" {
			t.Fatalf("run %d: %v %q", run, r.Err, r.Output)
		}
		// Each call of run() refuses leafStreak times in its first loop
		// and is then off for the rest of the execution, the numbers of
		// the second loop included.
		if off != 1 || declined != leafStreak {
			t.Fatalf("run %d: turned off %d times after %d refusals, want 1 after %d", run, off, declined, leafStreak)
		}
	}
	declined, off = 0, 0
	rare := phpProgramWidth(t, leafRefusedPrograms[1].src, 64)
	if r := rare.Run(vmConfig(t, 64)); r.Err != nil || string(r.Output) != "4000\n" {
		t.Fatalf("%v %q", r.Err, r.Output)
	}
	if off != 0 || declined != 10 {
		t.Fatalf("refusedrare: turned off %d times after %d refusals, want 0 after 10", off, declined)
	}
}

// TestVMLeafShapes checks which functions of the test programs leafOf
// takes, so that the programs exercise what their comments say: the
// arithmetic, comparison and modulo leaves, a constant operand loaded by
// a plain Const (twice), the Return through a Load (pass), and functions
// that must stay plain calls.
func TestVMLeafShapes(t *testing.T) {
	leaves := map[string]bool{}
	for _, src := range []string{leafPrograms[0].src, leafSampledPrograms[0].src, leafPassPrograms[0].src} {
		p := phpProgramWidth(t, src, 64)
		for i := range p.funcs {
			if i < len(p.leaves) && p.leaves[i] != nil {
				leaves[p.funcs[i].name] = true
			}
		}
	}
	for _, name := range []string{"add", "sub3", "lt", "same", "md", "sub", "mul", "cmp", "ne", "ni", "xr", "pass", "twice"} {
		if !leaves[name] {
			t.Errorf("%s is not a leaf", name)
		}
	}
	// d echoes, count_ loops, is_int_ casts, dflt has a default.
	for _, name := range []string{"d", "count_", "is_int_", "dflt", "run"} {
		if leaves[name] {
			t.Errorf("%s is a leaf", name)
		}
	}
}

// TestVMLeafCallLimits runs the leaf programs under each frames limit and
// a sweep of calls limits: the call that passes a limit must fail at the
// same instruction and step, with the same message, as the plain call
// (REQ-026).
func TestVMLeafCallLimits(t *testing.T) {
	srcs := []string{leafLoop, leafPrograms[0].src}
	show := func(r RunResult) string {
		return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
	}
	for _, src := range srcs {
		quick := phpProgramWidth(t, src, 64)
		plain := unquickened(quick)
		for depth := 1; depth <= 5; depth++ {
			for calls := 1; calls <= 260; calls += 7 {
				b := vmConfig(t, 64)
				b.Depth, b.Callbacks = depth, calls
				want := show(plain.Run(b))
				for i, v := range []*Program{quick, unchained(quick)} {
					a := vmConfig(t, 64)
					a.Depth, a.Callbacks = depth, calls
					if got := show(v.Run(a)); got != want {
						t.Fatalf("depth %d calls %d differ (%d)\ngot:   %s\nplain: %s", depth, calls, i, got, want)
					}
				}
			}
		}
	}
}

// TestVMLeafCallsCancelledMidRun cancels a loop of leaf calls from inside
// each write: the call after the write has to see the cancellation at the
// Call's poll, at the same step as the plain call (REQ-026).
func TestVMLeafCallsCancelledMidRun(t *testing.T) {
	// The do-while is entered at its first fCall right after the echo: no
	// Checkpoint lies between them, so the Call's own poll is the first.
	src := `<?php function add($a, $b) { return $a + $b; } function run() { $s = 0; for ($k = 0; $k < 30; $k++) { echo $s, ","; $i = 0; do { $s = add($s, $i); $i = $i + 1; } while ($i < 3); } return $s; } echo run();`
	if leafCalls(phpProgram(t, src)) == 0 {
		t.Fatal("no fCall in the program")
	}
	cancelledMidRun(t, src)
}

// TestVMLeafCallGuards runs fastCallLeaf by itself on the fCall of leafLoop
// under each condition that has to send the call down the plain path, and
// once on the plain path's own conditions: each refusal must leave the
// window, the steps, the calls count and the value stack as they were. The
// cancellation and the stop it looks for are not reachable from a PHP
// program at that point (a loop polls on entry and nothing in the chain
// cancels), so they are checked here.
func TestVMLeafCallGuards(t *testing.T) {
	p := phpProgramWidth(t, leafLoop, 64)
	var fn *vmFunction
	var op *fastOp
	for i := range p.funcs {
		for j := range p.funcs[i].fast {
			if p.funcs[i].fast[j].code == fCall {
				fn, op = &p.funcs[i], &p.funcs[i].fast[j]
			}
		}
	}
	if op == nil {
		t.Fatal("no fCall")
	}
	h, err := newHeap(64)
	if err != nil {
		t.Fatal(err)
	}
	args := p.fastCalls[op.k].args
	closed := make(chan struct{})
	close(closed)
	arr := value{kind: valueArray, array: &phpArray{}}
	cases := []struct {
		name string
		ok   bool
		set  func(s *vmState, win []value)
	}{
		{"plain", true, func(*vmState, []value) {}},
		{"cancelled", false, func(s *vmState, _ []value) { s.done = closed }},
		{"stopped", false, func(s *vmState, _ []value) { s.x.stop = completion{kind: endCancel} }},
		{"entering", false, func(s *vmState, _ []value) { s.entering = &vmCallInfo{} }},
		{"into", false, func(s *vmState, _ []value) { s.into.internal = true }},
		{"depth", false, func(s *vmState, _ []value) { s.x.limits.depth = 1 }},
		{"depth ok", true, func(s *vmState, _ []value) { s.x.limits.depth = 2 }},
		{"calls", false, func(s *vmState, _ []value) { s.x.calls = s.x.limits.callbacks }},
		{"pending", false, func(s *vmState, _ []value) { s.calls = []vmPendingCall{{depth: 2}} }},
		{"dest", false, func(_ *vmState, win []value) { win[op.dst] = arr }},
		{"undefined", false, func(_ *vmState, win []value) { win[args[1]] = value{} }},
		{"array", false, func(_ *vmState, win []value) { win[args[0]] = arr }},
		{"string", false, func(_ *vmState, win []value) { win[args[0]] = stringValue("x") }},
		{"overflow", false, func(_ *vmState, win []value) { win[args[0]] = value{kind: valueInt, integer: 1<<63 - 1} }},
		{"float", true, func(_ *vmState, win []value) { win[args[0]] = value{kind: valueFloat, floating: 0.5} }},
	}
	for _, c := range cases {
		win := make([]value, fn.nvals+fn.locals)
		win[args[0]] = value{kind: valueInt, integer: 40}
		win[args[1]] = value{kind: valueInt, integer: 2}
		f := &vmFrame{fn: fn, regs: win[:fn.nvals], locals: win[fn.nvals:]}
		x := &execution{frames: make([]executionFrame, 1), limits: executionLimits{depth: 10, callbacks: 100, output: 1}}
		s := &vmState{prog: p, x: x, h: h, frames: []*vmFrame{f}}
		s.vals.cur = make([]value, 32)
		c.set(s, win)
		before := append([]value(nil), win...)
		calls, top := x.calls, s.vals.top
		got := s.fastCallLeaf(win, op)
		if got != c.ok {
			t.Fatalf("%s: fastCallLeaf %v, want %v", c.name, got, c.ok)
		}
		for i, v := range s.vals.cur {
			if v.kind != valueUndefined {
				t.Fatalf("%s: stack slot %d left %+v", c.name, i, v)
			}
		}
		if s.vals.top != top {
			t.Fatalf("%s: stack top moved", c.name)
		}
		if !c.ok {
			for i := range win {
				if win[i] != before[i] {
					t.Fatalf("%s: refused call changed slot %d", c.name, i)
				}
			}
			if x.calls != calls {
				t.Fatalf("%s: refused call counted", c.name)
			}
			continue
		}
		if x.calls != calls+1 {
			t.Fatalf("%s: calls %d, want %d", c.name, x.calls, calls+1)
		}
		want := value{kind: valueInt, integer: 42}
		if c.name == "float" {
			want = value{kind: valueFloat, floating: 2.5}
		}
		if win[op.dst] != want {
			t.Fatalf("%s: result %+v, want %+v", c.name, win[op.dst], want)
		}
	}
}
