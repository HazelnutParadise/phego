package runtime

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HazelnutParadise/phego/internal/bytecode"
	"github.com/HazelnutParadise/phego/internal/phpnum"
)

// unquickened is a copy of p whose loop dispatches the format's
// instructions only and returns through ret only (no retSimple).
func unquickened(p *Program) *Program {
	q := *p
	q.funcs = append([]vmFunction(nil), p.funcs...)
	for i := range q.funcs {
		q.funcs[i].quick = q.funcs[i].code
		q.funcs[i].plainReturn = true
	}
	q.intFns = nil
	return &q
}

// unchained is a copy of p whose loop dispatches the quickened sequences
// one by one and never enters the fast chain.
func unchained(p *Program) *Program {
	q := *p
	q.funcs = append([]vmFunction(nil), p.funcs...)
	for i := range q.funcs {
		if q.funcs[i].quickBase != nil {
			q.funcs[i].quick = q.funcs[i].quickBase
		}
	}
	return &q
}

// chainEntries counts the instructions at which the loop enters the chain.
func chainEntries(p *Program) int {
	n := 0
	for i := range p.funcs {
		for _, in := range p.funcs[i].quick {
			if in.op == opFast {
				n++
			}
		}
	}
	return n
}

func quickenedCount(p *Program) int {
	n := 0
	for i := range p.funcs {
		f := &p.funcs[i]
		for pc := range f.quick {
			if f.quick[pc].op != f.code[pc].op {
				n++
			}
		}
	}
	return n
}

// quickPrograms exercise every guard of the quickened instructions: the
// plain integer path, and each way a sequence has to give up and run its
// instructions one by one.
var quickPrograms = []struct{ name, src string }{
	{"ints", `<?php function run() { $s = 0; for ($i = 0; $i < 50; $i++) { $s = ($s + $i * 3) % 1000; if ($i % 3 == 0) { $s += 2; } else { $s -= 1; } $s = $s ^ ($i & 5) | 1; } return $s; } echo run(), "\n";`},
	{"overflow", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $a = 9223372036854775800; for ($i = 0; $i < 12; $i++) { $a = $a + 1; echo $a, "\n"; } $b = -9223372036854775800; for ($i = 0; $i < 12; $i++) { $b = $b - 1; } d($b); $c = 3037000499; $c = $c * $c; d($c); $c = $c * 3; d($c); $i = 9223372036854775806; $i++; d($i); $i++; d($i); $j = -9223372036854775807; $j--; d($j); $j--; d($j); } run();`},
	{"modulo", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $x = 7; $z = 0; $m = -1; d($x % $m); try { d($x % $z); } catch (DivisionByZeroError $e) { echo $e->getMessage(), "\n"; } $n = -9223372036854775807 - 1; d($n % $m); } run();`},
	{"floats", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $s = 0.5; for ($i = 0; $i < 10; $i++) { $s = $s + $i; $t = $i * 1.5; if ($t < $s) { $s = $s - 1; } } d($s); $a = "5"; $b = $a + 1; d($b); $c = null; $d = $c + 2; d($d); $e = true; d($e + $e); } run();`},
	{"calls", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function two($a, $b) { return $a . "|" . $b; }
function dflt($a, $b = 5) { return $a + $b; }
function typed(int $a, $b) { return $a + $b; }
function byref(&$a, $b) { $a = $a + $b; }
function many($a, $b, $c, $e) { $a = $a + $b; return $a + $c + $e; }
function fact($n, $acc) { if ($n < 2) { return $acc; } $m = $n - 1; $a2 = $acc * $n; return fact($m, $a2); }
function keep($a, $b) { static $k = 0; $k = $k + $a; $g = function () use ($a, $b) { return $a . $b; }; return $g() . $k; }
class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function hold($o, $x) { echo "in\n"; return $x; }
function drop($o, $x) { $o = $x; echo "dropped\n"; return $o; }
function run() { $i = 1; $s = "s"; $f = 1.5; $n = null; $t = true; $arr = [1, 2];
echo two($i, $s), " ", two($f, $n), " ", two($t, $i), "\n"; echo two($u, $i), "\n"; $r = &$i; echo two($r, $i), "\n"; echo two($arr, $i), "\n";
echo dflt($i), dflt($i, $i), typed($i, $i), "\n"; byref($i, $f); d($i); echo many($i, $i, $i, $i), "\n"; echo fact($arr[1], $arr[0]), fact($f, $t), "\n"; $six = 6; $one = 1; echo fact($six, $one), "\n"; echo keep($six, $s), keep($one, $s), "\n";
$o = new D(1); echo hold($o, $six), "\n"; $o = null; echo "after\n"; $p = new D(2); echo drop($p, $six), "\n"; $p = null; echo "after2\n";
try { echo two($six), "\n"; } catch (ArgumentCountError $e) { echo $e->getMessage(), "\n"; } try { echo typed($s, $six), "\n"; } catch (TypeError $e) { echo $e->getMessage(), "\n"; } }
run();`},
	{"elemget", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
class D { public $self; function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function cyc($n) { $o = new D($n); $o->self = $o; return $o; }
function run() { $a = [10, 20.5, "s", null, true, [1, 2], 7 => 70, -3 => "neg", "k" => "v"]; $i = 0; $x = $a[$i]; d($x); $i = 1; $x = $a[$i]; d($x); $i = 2; $x = $a[$i]; d($x); $i = 3; $x = $a[$i]; d($x); $i = 4; $x = $a[$i]; d($x); $i = 5; $x = $a[$i]; echo $x[1], "\n"; $i = 7; $x = $a[$i]; d($x); $i = -3; $x = $a[$i]; d($x); $i = 6; $x = $a[$i]; d($x); $k = "k"; $x = $a[$k]; d($x); $f = 1.9; $x = $a[$f]; d($x);
$r = &$a[0]; $i = 0; $x = $a[$i]; d($x); $r = 11; $x = $a[$i]; d($x); $b = &$a; $x = $b[$i]; d($x); $n = null; $x = $n[$i]; d($x); $str = "abc"; $i = 1; $x = $str[$i]; d($x); $x = $u[$i]; d($x); $x = $a[$w]; d($x);
$s = 0; $p = [3, 1, 2, 0]; for ($j = 0; $j < 4; $j++) { $t = $p[$j]; $s = $s * 10 + $p[$t]; } d($s);
$objs = [cyc(1), cyc(2)]; $one = [cyc(3)]; $z = 0; $q = $one[$z]; $h = [5, 6]; $g = [$h, $objs]; $v = $h[$z]; d($v); $v = $g[$z]; $z = 1; $v = $h[$z]; d($v); $w2 = $objs[$z]; echo $w2->n, "\n"; $objs = null; $one = null; $q = null; $w2 = null; echo "end\n"; }
run(); echo "after\n";`},
	{"arraywrite", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function show($a) { foreach ($a as $k => $v) { echo $k, "="; if ($v === null) { echo "N"; } elseif ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ((string)$k === "arr") { echo "[", $v[0], "]"; } elseif ((string)$k === "obj") { echo "o", $v->n; } else { echo $v; } echo " "; } echo "\n"; }
class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function run() { $a = [1, 2.5, "s", null, true]; $i = 0; $v = 9; $a[$i] = $v; $i = 1; $a[$i] = "t"; $i = 2; $a[$i] = 3.5; $i = 3; $a[$i] = false; $i = 4; $a[$i] = null; show($a); $i = 7; $a[$i] = 70; $i = -2; $a[$i] = "neg"; $a[] = "app"; $i = 5; $a[$i] = 50; show($a);
$b = $a; $i = 0; $a[$i] = "own"; $b[] = "b"; echo $a[0], $b[0], "\n"; $r = &$a[1]; $i = 1; $a[$i] = "viaref"; echo $r, "\n"; $c = &$a; $i = 2; $c[$i] = "alias"; $c[] = "aliasapp"; echo $a[2], "\n";
$m = ["arr" => [1], "obj" => new D(1), 0 => new D(2)]; $i = 0; $m[$i] = 5; echo "over\n"; $k = "obj"; $m[$k] = 6; $k = "arr"; $m[$k] = 7; $f = 1.7; $m[$f] = "float"; $t = true; $m[$t] = "bool"; $n = null; $m[$n] = "null"; show($m);
$x = ($a[$i] = 44); d($x); $i = 3; $y = $a[$i] = $u; d($y); $z = null; $i = 0; $z[$i] = 1; $z[] = 2; show($z); $fl = false; $fl[$i] = 1; $fl[] = 3; show($fl); $st = "abc"; $st[$i] = "X"; echo $st, "\n"; try { $st[] = "y"; } catch (Error $e) { echo $e->getMessage(), "\n"; }
$big = [9223372036854775807 => 1]; try { $big[] = 2; } catch (Error $e) { echo $e->getMessage(), "\n"; } $p = [1, 2, 3]; foreach ($p as $pk => $pv) { $j = $pk + 3; $p[$j] = $pv * 2; $p[] = 0; if ($pk == 0) { $p[$pk] = 100; } } show($p); $g = [[1, 2], [3]]; $i = 1; $j = 0; $g[$i][$j] = 30; $g[$i][] = 31; echo $g[1][0], $g[1][1], "\n";
$w = []; for ($q = 0; $q < 20; $q++) { $w[] = $q; } for ($q = 0; $q < 20; $q++) { $w[$q] = $w[$q] * 2; } $q = 19; d($w[$q]); $o = new D(3); $h = [$o]; $o = null; $i = 0; $h[$i] = 1; echo "gone\n"; }
run(); echo "after\n";`},
	{"returns", `<?php class D { public $n; public $k = 0; function __construct($n) { $this->n = $n; } function __destruct() { echo "~", $this->n, "\n"; } function m($x) { $this->k = $this->k + $x; return $this->k; } static function s($x) { return $x * 2; } function self() { return $this; } }
function plain($a, $b) { $c = $a . $b; return $c; } function deep($n) { if ($n == 0) { return 0; } return deep($n - 1) + 1; } function mk($n) { return new D($n); } function arr($n) { return [$n, $n]; }
function run() { $o = new D(1); $s = 0; for ($i = 0; $i < 5; $i++) { $s = $s + $o->m($i); } echo $s, " ", D::s(4), " ", plain("a", 1.5), " ", deep(20), "\n";
echo (new D(2))->m(7), "\n"; echo "after2\n"; echo mk(3)->m(1), "\n"; echo "after3\n"; $t = new D(4); $u = $t->self(); $t = null; echo $u->m(2), "\n"; $u = null; echo "after4\n";
$k = 3; $f = function ($x) use ($k) { return $x * $k; }; $g = fn ($x) => $x + $k; $s2 = 0; for ($i = 0; $i < 4; $i++) { $s2 = $s2 + $f($i) + $g($i); } echo $s2, "\n"; echo (function ($x) { return $x + 1; })(41), "\n";
$h = function () { return new D(5); }; $r = $h(); echo $r->n, "\n"; $r = null; $a = arr(6); echo $a[1], "\n"; $o = null; echo "end\n"; }
run(); echo "after\n";`},
	{"appends", `<?php function run() { $a = ""; $b = ""; for ($i = 0; $i < 30; $i++) { $a .= "a" . $i; $t = "t" . $i; $b .= $t; if ($i == 10) { $c = $a; } } $c .= "!"; $a .= "?"; echo $a, "\n", $b, "\n", $c, "\n";
$s = [ "", "", "", "", "", "" ]; for ($i = 0; $i < 12; $i++) { for ($j = 0; $j < 6; $j++) { $s[$j] .= $j; } } echo implode_($s), "\n"; $d = "xy"; for ($i = 0; $i < 4; $i++) { $d .= $d; } echo $d, "\n"; $e = "e"; $f = $e . "1"; $g = $f . "2"; $h = $f . "3"; echo $f, $g, $h, "\n"; $k = ""; for ($i = 0; $i < 5; $i++) { $k = $k . $i; $m = $k; $m .= "-"; echo $m; } echo "\n", $k, "\n"; }
function implode_($a) { $r = ""; foreach ($a as $v) { $r .= $v . ","; } return $r; }
run();`},
	{"thisprops", `<?php class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
class P { public $a = 1; public int $i = 2; public ?int $ni = null; public string $s = "s"; public float $f = 1.5; protected $p = 3; private $q = 4; public readonly int $r; public $o; public $arr = [1]; public $u;
 function __construct() { $this->r = 9; $this->o = new D("o"); }
 function run() { for ($k = 0; $k < 3; $k++) { $this->a = $this->a + $k; $this->i = $this->i * 2; $this->f = $this->f + $k; $this->s = $this->s . $k; $this->p = $this->p + $this->q; $this->q = $this->q - 1; $this->a++; $this->i--; }
  echo $this->a, " ", $this->i, " ", $this->f, " ", $this->s, " ", $this->p, " ", $this->q, " ", $this->r, "\n";
  try { $this->i = "12"; echo $this->i, "\n"; $this->i = 1.0; echo $this->i, "\n"; $this->i = "x"; } catch (TypeError $e) { echo $e->getMessage(), "\n"; }
  try { $this->i = 1.5; } catch (TypeError $e) { echo "TE\n"; } echo $this->i, "\n";
  $this->f = 3; var_dump_($this->f); $this->ni = 5; $this->ni = null; var_dump_($this->ni); $this->s = 5; var_dump_($this->s);
  try { $this->r = 10; } catch (Error $e) { echo $e->getMessage(), "\n"; }
  $x = &$this->a; $this->a = 100; echo $x, "\n"; $x = 7; echo $this->a, "\n"; unset($x);
  $this->o = 5; echo "after o\n"; $this->arr = 2; echo $this->arr, "\n"; echo $this->u === null ? "null" : "set", "\n"; $this->dyn = 1; echo $this->dyn, "\n";
  $big = 9223372036854775807; $this->a = $big; $this->a++; var_dump_($this->a); }
}
function var_dump_($v) { if (is_int_($v)) { echo "int ", $v; } elseif ($v === null) { echo "null"; } else { echo "other ", $v; } echo "\n"; }
function is_int_($v) { return $v === (int)$v && !($v === (float)$v); }
class Q extends P { function sub() { $this->p = $this->p + 1; echo $this->p, "\n"; } }
class M { private $data = ["x" => 1]; function __get($n) { echo "get $n\n"; return $this->data[$n] ?? 0; } function __set($n, $v) { echo "set $n\n"; $this->data[$n] = $v; } function t() { $this->x = $this->x + 1; echo $this->x, "\n"; } }
$p = new P; $p->run(); $q = new Q; $q->sub(); $q->run(); (new M)->t(); $p = null; echo "end\n";`},
	{"chainarrays", `<?php class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function show($a) { foreach ($a as $k => $v) { echo $k, "=", is_null_($v) ? "N" : $v, " "; } echo "\n"; }
function is_null_($v) { return $v === null; }
function run() { $a = [5, 6, 7, 8]; $s = 0; for ($i = 0; $i < 4; $i++) { $s = $s + $a[$i]; $a[$i] = $s % 10; } show($a); echo $s, "\n";
$b = $a; for ($i = 0; $i < 4; $i++) { $b[$i] = $b[$i] + 1; } show($a); show($b);
$m = ["x" => 1, "y" => 2]; $ks = "x"; for ($i = 0; $i < 3; $i++) { $m[$ks] = $m[$ks] + $i; } show($m);
$r = [1, 2, 3]; $ref = &$r[1]; for ($i = 0; $i < 3; $i++) { $r[$i] = $r[$i] * 10; } echo $ref, "\n"; show($r);
$alias = [1, 2]; $al = &$alias; for ($i = 0; $i < 2; $i++) { $alias[$i] = $alias[$i] + 5; } show($al);
$o = [new D(1), 2, 3]; for ($i = 0; $i < 3; $i++) { $o[$i] = $i; } echo "after o\n"; show($o);
$g = [1, 2, 3]; for ($i = 0; $i < 5; $i++) { $g[$i] = $i * 2; } show($g); $h = []; for ($i = 3; $i >= 0; $i--) { $h[$i] = $i; } show($h);
$n = [1, 2]; for ($i = 0; $i < 3; $i++) { $n[$i] = $n[$i] + 1; } show($n);
$u = [1, 2]; for ($i = 0; $i < 2; $i++) { $u[$i] = $undef; } show($u); $f = [1.5, 2.5]; $fk = 0; for ($i = 0; $i < 2; $i++) { $f[$fk] = $f[$fk] + 1; } show($f);
$sk = ["10" => "a", "b" => "c"]; $k1 = "10"; $k2 = "b"; for ($i = 0; $i < 2; $i++) { $sk[$k1] = $sk[$k1] . $i; $sk[$k2] = $i; } show($sk);
$nest = [[1], 2]; for ($i = 0; $i < 2; $i++) { $nest[$i] = $i; } show($nest); $s2 = "str"; for ($i = 0; $i < 2; $i++) { $s2[$i] = "X"; } echo $s2, "\n";
$big = [9223372036854775806 => 0]; $bk = 9223372036854775806; for ($i = 0; $i < 2; $i++) { $big[$bk] = $big[$bk] + 1; } show($big); }
run(); echo "end\n";`},
	{"chainassoc", `<?php class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function run() { $keys = ["a", "b", "c", "d"]; $m = ["a" => 1, "b" => 2, "c" => 3, "d" => 4]; $s = 0;
for ($i = 0; $i < 8; $i++) { $k = $keys[$i % 4]; $m[$k] = $m[$k] + $i; $s = $s + $m[$keys[($i + 1) % 4]]; } echo $s, " ", $m["a"], $m["b"], $m["c"], $m["d"], "\n";
$v = [10, 20, 30]; $t = 0; for ($i = 0; $i < 5; $i++) { $x = $v[$i % 4]; $t = $t + $x; } echo $t, "\n";
$w = [1.5 => "f", 2 => "two"]; $fk = 1.7; for ($i = 0; $i < 2; $i++) { $y = $w[$fk + $i]; echo $y, "\n"; }
$z = ["" => "empty", 0 => "zero"]; $nk = null; for ($i = 0; $i < 2; $i++) { $q = $z[$i == 0 ? $nk : $i - 1]; echo $q, "\n"; }
$nest = [[1, 2], [3, 4]]; for ($i = 0; $i < 2; $i++) { $row = $nest[$i % 2]; echo $row[1], "\n"; }
$objs = [new D(1), new D(2)]; for ($i = 0; $i < 2; $i++) { $o = $objs[$i % 2]; echo $o->n, "\n"; } $objs = null; echo "after objs\n"; $o = null; echo "after o\n";
$hold = new D(3); for ($i = 0; $i < 2; $i++) { $hold = $keys[$i]; } echo $hold, "\n";
$arrv = [1, 2]; for ($i = 0; $i < 2; $i++) { $arrv = $i; } echo $arrv, "\n"; $refd = 1; $rr = &$refd; for ($i = 0; $i < 2; $i++) { $refd = $keys[$i]; } echo $rr, "\n";
$str = "hello"; for ($i = 0; $i < 3; $i++) { $c = $str[$i % 5]; echo $c; } echo "\n"; $nul = null; for ($i = 0; $i < 2; $i++) { $c = $nul[$i]; } echo "done\n"; }
run(); echo "end\n";`},
	{"chainforeach", `<?php class D { public $p = 1; public $q = "x"; function __construct(public $n = 0) {} function __destruct() { echo "~", $this->n, "\n"; } }
function gen() { for ($i = 0; $i < 3; $i++) { yield "g$i" => $i * 2; } }
function run() { $a = [3 => "c", "k" => "v", 7 => 1.5, -2 => true, "0" => null]; foreach ($a as $k => $v) { echo $k, ":", $v === null ? "N" : ($v === true ? "T" : $v), " "; } echo "\n";
$s = 0; foreach ([1, 2, 3, 4] as $v) { $s = $s + $v; if ($v == 2) { continue; } $s = $s * 2; } echo $s, "\n";
$h = [1, 2, 3, 4, 5]; unset($h[1]); unset($h[3]); $t = 0; foreach ($h as $k => $v) { $t = $t + $k * $v; } echo $t, "\n";
$m = [1, 2, 3]; foreach ($m as $k => $v) { $m[$k + 3] = $v; if ($k == 1) { $m[0] = 99; } } echo $m[0], $m[3], $m[5], "\n";
$e = []; foreach ($e as $v) { echo "never"; } $x = 5; $r = [1, 2]; $r[1] = &$x; foreach ($r as $v) { echo $v; } echo "\n";
$n = [[1, 2], [3]]; foreach ($n as $k => $v) { echo $k, "=", $v[0]; } echo "\n"; $o = [new D(1), new D(2)]; foreach ($o as $v) { echo $v->n; } echo "\n"; $v = null; $o = null; echo "after o\n";
foreach (gen() as $k => $v) { echo $k, $v; } echo "\n"; foreach (new D(3) as $k => $v) { echo $k, $v; } echo "\n";
$b = [1, 2, 3, 4]; foreach ($b as $v) { if ($v == 3) { break; } echo $v; } echo "|", $v, "\n"; $c = [1, 2, 3]; foreach ($c as &$w) { $w = $w * 3; } unset($w); foreach ($c as $k => $v) { echo $v; } echo "\n";
$keep = new D(4); $z = ["a" => 1]; foreach ($z as $keep) { } echo "after keep\n"; $only = ["p" => 1, "q" => 2]; foreach ($only as $k => $unused) { echo $k; } echo "\n";
$big = []; for ($i = 0; $i < 40; $i++) { $big[$i] = $i; } $u = 0; foreach ($big as $k => $v) { $u = $u + $v * $k; } echo $u, "\n"; }
run(); echo "end\n";`},
	{"undefined", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $s = $u + 1; d($s); $t = 2 * $w; d($t); if ($q < 3) { echo "lt\n"; } $z++; d($z); $y--; d($y); } run();`},
	{"references", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $i = 0; $r = &$i; for ($k = 0; $k < 5; $k++) { $i = $i + 2; $r = $r * 2; $r++; } d($i); d($r); $a = [1, 2]; $e = &$a[0]; $e = $e + 5; $e++; d($a); } run();`},
	{"destructors", `<?php class D { function __construct(public $n) {} function __destruct() { echo "~", $this->n, "\n"; } }
function mk($n) { return new D($n); }
function run() { $i = 1; $o = mk(1); $x = $o->n + $i; echo "a\n"; $o = $i + $x; echo "b $o\n"; $p = mk(2); $p = $i * 2; echo "c $p\n"; $q = mk(3); if ($i < 2) { $q = $i - 1; } echo "d $q\n"; $w = mk(4); $w++ ; } try { run(); } catch (TypeError $e) { echo $e->getMessage(), "\n"; }`},
	{"globals", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } $s = 0; for ($i = 0; $i < 20; $i++) { $s = $s + $i * 2; if ($s % 7 == 0) { $s++; } } echo $s, "\n"; function g() { global $s; $s = $s + 1; $s++; return $s < 500; } d(g()); d($s);`},
	{"strings", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } elseif ((int)$v === $v) { echo "i", $v; } else { echo "?", $v; } echo "\n"; } function run() { $a = "abc"; $b = "abd"; d($a < $b); d($a == $b); d($a === $a); $n = "10"; $m = 9; d($n < $m); d($n == 10); d($m === 9); d($m !== 9); d($m != 9); d($m <= 9); } run();`},
	{"elements", `<?php function run() { $a = [1, 2, 3]; $i = 1; $a[0] = $a[0] + $i; $a[1]++; $a[2]--; $b = $i < 3; $c = $a[1] == 3; if ($b) { echo "b"; } if ($c) { echo "c"; } echo $a[0], $a[1], $a[2], "\n"; $o = new stdClass; $o->n = 1; $o->n = $o->n + $i; $o->n++; echo $o->n, "\n"; } run();`},
	{"dowhile", `<?php $i = 0; $s = 0; do { $s = $s + $i; $i = $i + 1; } while ($i < 40); echo $s, "\n";`},
	{"static", `<?php function c() { static $n = 0; $n = $n + 1; $n++; return $n; } c(); c(); echo c(), "\n"; $f = function ($x) use (&$acc) { $acc = $acc + $x; return $acc * 2; }; $acc = 1; echo $f(3), " ", $acc, "\n";`},
}

// quickSampledPrograms are too long to run under every step limit: like the
// workloads they run under 700 evenly spaced limits. intedges applies every
// integer operation of the sequences to every pair of 16 integers around
// the 32-bit and 64-bit limits, with operands in variables and as
// constants, into a variable and into a branch. floatedges applies
// every quickened float operation to every pair of 20 integer and float
// values around the edges of both types, once into a variable and once
// into a branch; it runs on the 64-bit and the 32-bit profile. floatloop
// does the same inside a loop that stays in the fast chain, so the chain's
// own float block runs: constant left operands, <=, the operations it hands
// to numericBinary and stored comparisons.
var quickSampledPrograms = []struct{ name, src string }{
	{"intedges", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function pair($a, $b) { $r = $a + $b; d($r); $r = $a - $b; d($r); $r = $a * $b; d($r); $r = $a & $b; d($r); $r = $a | $b; d($r); $r = $a ^ $b; d($r); try { $r = $a % $b; d($r); } catch (DivisionByZeroError $e) { echo "div0\n"; } $r = $a < $b; d($r); $r = $a <= $b; d($r); $r = $a == $b; d($r); $r = $a != $b; d($r); $r = $a === $b; d($r); $r = $a !== $b; d($r); if ($a < $b) { echo "lt"; } if ($a <= $b) { echo "le"; } if ($a == $b) { echo "eq"; } if ($a != $b) { echo "ne"; } if ($a === $b) { echo "id"; } if ($a !== $b) { echo "ni"; } $r = $a + 1; d($r); $r = 1 - $a; d($r); $r = $a * 3; d($r); $r = $a % 7; d($r); try { $r = 7 % $b; d($r); } catch (DivisionByZeroError $e) { echo "div0\n"; } if ($a < 2) { echo "c"; } if (0 == $b) { echo "z"; } $a++; d($a); $b--; d($b); echo "\n"; }
function run() { $vals = [0, 1, -1, 2, -2, 3, 7, 46341, -46341, 2147483647, -2147483647, 3037000499, 3037000500, 4611686018427387904, 9223372036854775807, -9223372036854775807]; foreach ($vals as $a) { foreach ($vals as $b) { pair($a, $b); } } $m = -9223372036854775807 - 1; pair($m, -1); pair($m, 1); pair(-1, $m); $n = -2147483647 - 1; pair($n, -1); pair($n, $n); $s = 0; for ($i = 0; $i < 40; $i++) { $s = ($s + $i * 3) % 17; if ($i % 3 == 0) { $s += 2; } else { $s -= 1; } $s = $s ^ ($i & 5) | 1; } d($s); }
run();`},
	{"floatedges", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function pair($a, $b) { $r = $a + $b; d($r); $r = $a - $b; d($r); $r = $a * $b; d($r); $r = $a < $b; d($r); $r = $a <= $b; d($r); $r = $a == $b; d($r); $r = $a != $b; d($r); $r = $a === $b; d($r); $r = $a !== $b; d($r); if ($a < $b) { echo "lt"; } if ($a <= $b) { echo "le"; } if ($a == $b) { echo "eq"; } if ($a != $b) { echo "ne"; } if ($a === $b) { echo "id"; } if ($a !== $b) { echo "ni"; } echo "\n"; }
function run() { $inf = 1e308 * 10; $nan = $inf - $inf; $nz = -1 * 0.0; $vals = [0, 1, -1, 2, 9007199254740993, -9007199254740993, 9223372036854775807, 0.0, $nz, 1.0, 1.5, -2.25, 0.1, 9007199254740992.0, 9.2233720368547758e18, 1e308, 5e-324, $inf, -$inf, $nan]; foreach ($vals as $a) { foreach ($vals as $b) { pair($a, $b); } } $s = 0.1; for ($i = 0; $i < 30; $i++) { $x = $i * 0.3; $s = $s + $x; if ($x < $s) { $s = $s - 0.7; } $s = $s * 1.01; } d($s); }
run();`},
	{"floatloop", `<?php function d($v) { if ($v === true) { echo "T"; } elseif ($v === false) { echo "F"; } elseif ($v === null) { echo "N"; } else { echo "?", $v; } echo "\n"; }
function run() { $inf = 1e308 * 10; $nan = $inf - $inf; $nz = -1 * 0.0; $vals = [0, 1, -1, 2, 9007199254740993, 9223372036854775807, -9223372036854775807, 0.0, $nz, 1.5, -2.25, 0.1, 9.2233720368547758e18, 1e308, 5e-324, $inf, -$inf, $nan]; $o = []; $n = 0; $c = 0; foreach ($vals as $a) { foreach ($vals as $b) { $r = $a + $b; $o[$n] = $r; $n++; $r = $a - $b; $o[$n] = $r; $n++; $r = $a * $b; $o[$n] = $r; $n++; $r = 1.5 + $b; $o[$n] = $r; $n++; $r = 0.5 * $a; $o[$n] = $r; $n++; $r = $a < $b; $o[$n] = $r; $n++; $r = $a <= $b; $o[$n] = $r; $n++; $r = $a == $b; $o[$n] = $r; $n++; $r = $a != $b; $o[$n] = $r; $n++; $r = $a === $b; $o[$n] = $r; $n++; $r = $a !== $b; $o[$n] = $r; $n++; if ($a <= $b) { $c++; } if ($a == $b) { $c = $c + 2; } if ($a != $b) { $c = $c + 3; } if (2.5 < $b) { $c = $c + 5; } } } d($c); foreach ($o as $v) { d($v); } }
run();`},
}

// TestVMQuickenedMatchesPlain runs each program with and without quickened
// instructions: unlimited, under every step limit up to its length (the
// workload programs, tens of thousands of steps long, under 700 evenly
// spaced limits) and with a context cancelled from the start. The end, the
// output, the returned value and the step count must be the same (REQ-001,
// REQ-025, REQ-026).
func TestVMQuickenedMatchesPlain(t *testing.T) {
	type prog struct {
		name, src string
		every     bool // every step limit, not a sample
		width     int
	}
	var progs []prog
	for _, p := range quickPrograms {
		progs = append(progs, prog{p.name, p.src, true, 64})
	}
	for _, p := range quickSampledPrograms {
		progs = append(progs, prog{p.name, p.src, false, 64}, prog{p.name + "_32", p.src, false, 32})
	}
	for _, w := range loadVMWorkloads(t) {
		src, err := os.ReadFile(filepath.Join("testdata", "vmbench", w.File))
		if err != nil {
			t.Fatal(err)
		}
		progs = append(progs, prog{"workload_" + w.Name, string(src), false, 64})
	}
	total, chained := 0, 0
	for _, pr := range progs {
		t.Run(pr.name, func(t *testing.T) {
			quick := phpProgramWidth(t, pr.src, pr.width)
			plain := unquickened(quick)
			// Each program runs three ways: through the fast chain,
			// through the quickened sequences alone, and plain.
			variants := []struct {
				name string
				p    *Program
			}{{"chain", quick}, {"quick", unchained(quick)}}
			total += quickenedCount(quick)
			chained += chainEntries(quick)
			show := func(r RunResult) string {
				return fmt.Sprintf("end=%v steps=%d return=%s err=%v out=%q", r.End, r.Steps, encodeSnapshot(r.Return), r.Err, r.Output)
			}
			full := plain.Run(vmConfig(t, pr.width))
			for _, v := range variants {
				if got := v.p.Run(vmConfig(t, pr.width)); show(got) != show(full) {
					t.Fatalf("unlimited run differs\n%s: %s\nplain: %s", v.name, show(got), show(full))
				}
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
				for _, v := range variants {
					a := vmConfig(t, pr.width)
					a.Steps = int64(limit)
					if got := show(v.p.Run(a)); got != want {
						t.Fatalf("step limit %d differs\n%s: %s\nplain: %s", limit, v.name, got, want)
					}
				}
			}
			// A context cancelled from the start is seen at the first poll.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			b := vmConfig(t, pr.width)
			b.Context = ctx
			want := show(plain.Run(b))
			for _, v := range variants {
				a := vmConfig(t, pr.width)
				a.Context = ctx
				if got := show(v.p.Run(a)); got != want {
					t.Fatalf("cancelled run differs\n%s: %s\nplain: %s", v.name, got, want)
				}
			}
		})
	}
	if total == 0 {
		t.Fatal("no program has a quickened instruction")
	}
	if chained == 0 {
		t.Fatal("no program enters the fast chain")
	}
}

// cancelAfter is an output writer that cancels a context during its n-th
// write: the run sees the cancellation at its next poll.
type cancelAfter struct {
	n      int
	cancel context.CancelFunc
	out    []byte
}

func (c *cancelAfter) Write(p []byte) (int, error) {
	c.out = append(c.out, p...)
	if c.n--; c.n == 0 {
		c.cancel()
	}
	return len(p), nil
}

// TestVMQuickenedCancelledMidRun cancels a run from inside each of its
// writes in turn. The loops end in a backward Branch that a quickened
// sequence runs, so the poll of that Branch is the one that has to see the
// cancellation, at the same step as the plain Branch (REQ-026).
func TestVMQuickenedCancelledMidRun(t *testing.T) {
	for _, src := range []string{
		`<?php function run() { $i = 0; $s = 0; do { $s = $s + $i; echo $i, ","; $i = $i + 1; } while ($i < 12); $j = 0; do { echo "j"; $j++; } while ($j != 6); return $s; } echo run();`,
		// The same loops on floats and on an integer compared with a float.
		`<?php function run() { $i = 0.0; $s = 0.5; do { $s = $s + $i; echo $i, ","; $i = $i + 0.5; } while ($i < 6); $j = 0; do { echo "j"; $j = $j + 1.0; } while ($j != 6); return $s; } echo run();`,
		// Array element reads and writes in a loop that runs in the chain.
		`<?php function run() { $a = [1, 2, 3, 4, 5, 6]; $s = 0; $i = 0; do { $s = $s + $a[$i % 6]; $k = $i % 6; $a[$k] = $s % 100; echo $s, ","; $i = $i + 1; } while ($i < 12); return $s; } echo run();`,
		// A foreach over an array that runs in the chain.
		`<?php function run() { $a = []; for ($i = 0; $i < 12; $i++) { $a[$i] = $i * 3; } $s = 0; foreach ($a as $k => $v) { $s = $s + $v + $k; echo $s, ","; } return $s; } echo run();`,
		// Calls in a loop: the fused prologue and arguments around the
		// Call's own poll.
		`<?php function add($a, $b) { echo $a, ","; return $a + $b; } function run() { $i = 0; $s = 0; do { $s = add($s, $i); $i = $i + 1; } while ($i < 12); $j = 0; do { echo "j"; $j++; } while ($j != 6); return $s; } echo run();`,
	} {
		cancelledMidRun(t, src)
	}
}

func cancelledMidRun(t *testing.T, src string) {
	quick := phpProgram(t, src)
	plain := unquickened(quick)
	if quickenedCount(quick) == 0 {
		t.Fatal("the program has no quickened instruction")
	}
	run := func(p *Program, n int) string {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		w := &cancelAfter{n: n, cancel: cancel}
		cfg := vmConfig(t, 64)
		cfg.Context, cfg.Output = ctx, w
		r := p.Run(cfg)
		return fmt.Sprintf("end=%v steps=%d err=%v out=%q", r.End, r.Steps, r.Err, w.out)
	}
	cancelled := 0
	for n := 1; n <= 40; n++ {
		want := run(plain, n)
		if got := run(quick, n); got != want {
			t.Fatalf("cancelled in write %d\nchain: %s\nplain: %s", n, got, want)
		}
		if got := run(unchained(quick), n); got != want {
			t.Fatalf("cancelled in write %d\nquick: %s\nplain: %s", n, got, want)
		}
		if strings.Contains(want, "end=Cancel") {
			cancelled++
		}
	}
	if cancelled < 20 {
		t.Fatalf("only %d of 40 runs ended cancelled", cancelled)
	}
}

// TestVMQuickBinaryMatchesFastBinary checks the two copies of the integer
// operations against each other: for every operation a sequence may run and
// operands around the overflow and division edges, the quickened sequence
// either gives up or computes what fastBinary computes (REQ-001).
func TestVMQuickBinaryMatchesFastBinary(t *testing.T) {
	edges := []int64{0, 1, -1, 2, -2, 3, 7, 46341, -46341, 3037000499, 3037000500, 1<<31 - 1, -1 << 31, 1 << 31, 1<<62 + 5, 1<<63 - 1, -1 << 63, -1<<63 + 1}
	ops := []bytecode.BinaryOp{bytecode.Add, bytecode.Subtract, bytecode.Multiply, bytecode.Modulo, bytecode.BitAnd, bytecode.BitOr, bytecode.BitXor,
		bytecode.Less, bytecode.LessOrEqual, bytecode.Equal, bytecode.NotEqual, bytecode.Identical, bytecode.NotIdentical}
	for _, width := range []int{64, 32} {
		h, err := newHeap(width)
		if err != nil {
			t.Fatal(err)
		}
		s := &vmState{h: h, next: 1 << 40}
		for _, op := range ops {
			if !quickBinaryOp(op) {
				t.Fatalf("operation %d is not quickened", op)
			}
			for _, i := range edges {
				for _, j := range edges {
					if !h.inRange(i) || !h.inRange(j) {
						continue
					}
					f := &vmFrame{regs: []value{{kind: valueInt, integer: i}, {kind: valueInt, integer: j}, {}}}
					q := &vmInstr{op: opQuickBinary, aux: uint16(op), a: 2, b: 0, c: 1, nkill: 2 << 8}
					want, fast := s.fastBinary(op, f.regs[0], f.regs[1])
					_, ok, _ := s.quickBinary(f, q, 0)
					if ok != fast {
						t.Fatalf("width %d op %d (%d, %d): quick ok=%v, fast ok=%v", width, op, i, j, ok, fast)
					}
					if ok && f.regs[2] != want {
						t.Fatalf("width %d op %d (%d, %d): quick %+v, fast %+v", width, op, i, j, f.regs[2], want)
					}
				}
			}
		}
	}
}

// TestVMFusedCandidateIsDispatched keeps the superinstruction benchmark
// candidate honest: the loop must reach its fused instruction.
func TestVMFusedCandidateIsDispatched(t *testing.T) {
	a := newAsm(t, 64)
	vmWorkloads[1].build(a) // branch
	p := fusedProgram(a.program())
	fused := 0
	for i := range p.funcs {
		for _, in := range p.funcs[i].quick {
			if in.op == opFusedCompareBranch {
				fused++
			}
		}
	}
	if fused == 0 {
		t.Fatal("the loop of the fused candidate dispatches no fused instruction")
	}
}

// TestMulExact64MatchesPHPNum checks the chain's 64-bit multiplication
// against phpnum.MulExact, which the plain path uses.
func TestMulExact64MatchesPHPNum(t *testing.T) {
	edges := []int64{0, 1, -1, 2, -2, 3, 7, 46341, -46341, 3037000499, 3037000500, -3037000500, 1<<31 - 1, -1 << 31, 1 << 31, 1 << 32, 1<<62 + 5, 1 << 62, -1 << 62, 1<<63 - 1, -1 << 63, -1<<63 + 1, 6074001000, -6074001000}
	for _, a := range edges {
		for _, b := range edges {
			want, wantOK := phpnum.MulExact(a, b, 64)
			got, ok := mulExact64(a, b)
			if ok != wantOK || ok && got != want {
				t.Fatalf("%d * %d: mulExact64 %d %v, phpnum %d %v", a, b, got, ok, want, wantOK)
			}
		}
	}
}

// TestVMFastOpsMatchFastBinary runs each operation of the chain by itself,
// with the right operand in a register and as a constant, over the integer
// edges of both widths, and compares it with fastBinary,
// which the plain Binary uses: the chain, quickBinary and fastBinary are
// three copies of the same arithmetic.
func TestVMFastOpsMatchFastBinary(t *testing.T) {
	ints := []int64{0, 1, -1, 2, -2, 3, 7, 46341, -46341, 3037000499, 3037000500, 1<<31 - 1, -1 << 31, 1 << 31, 1<<62 + 5, 1<<63 - 1, -1 << 63, -1<<63 + 1}
	codes := map[bytecode.BinaryOp]uint8{bytecode.Add: fAdd, bytecode.Subtract: fSub, bytecode.Multiply: fMul, bytecode.Modulo: fMod,
		bytecode.BitAnd: fAnd, bytecode.BitOr: fOr, bytecode.BitXor: fXor, bytecode.Less: fLtBr, bytecode.LessOrEqual: fLeBr,
		bytecode.Equal: fEqBr, bytecode.NotEqual: fNeBr, bytecode.Identical: fIdBr, bytecode.NotIdentical: fNiBr}
	for _, width := range []int{64, 32} {
		h, err := newHeap(width)
		if err != nil {
			t.Fatal(err)
		}
		var vals []value
		for _, i := range ints {
			if h.inRange(i) {
				vals = append(vals, value{kind: valueInt, integer: i})
			}
		}
		for bop, code := range codes {
			for _, x := range vals {
				for _, y := range vals {
					for _, constant := range []bool{false, true} {
						for _, stored := range []bool{false, true} {
							branch := code >= fLtBr && code <= fNiBr
							if stored && !branch {
								continue
							}
							op := fastOp{code: code, n: 3, bop: uint8(bop), x: 0, y: 1, yc: constant, dst: 2, next: 1, alt: 2, npc: 10, apc: 20, at: 2}
							if stored {
								op.code = fCmp // the comparison stored as a bool
								op.alt = 1
							}
							fn := &vmFunction{nvals: 3, fast: []fastOp{op, {code: fExit, pc: 10, npc: 10}, {code: fExit, pc: 20, npc: 20}}, fastAt: []int32{1}, quick: []vmInstr{{op: opFast}}, fastChecks: []fastCheck{{}}}
							if constant {
								fn.fast[0].y = 0
							}
							specializeFast(&fn.fast[0], []value{y})
							win := []value{x, y, {}}
							f := &vmFrame{fn: fn, regs: win}
							s := &vmState{h: h, next: 1 << 40, steps: 1, prog: &Program{consts: []value{y}}}
							npc, how := s.runFast(f, 0)
							want, ok := s.fastBinary(bop, x, y)
							what := fmt.Sprintf("width %d op %d (%+v, %+v) constant=%v stored=%v", width, bop, x, y, constant, stored)
							if ran := how == fastGo; ran != ok {
								t.Fatalf("%s: chain ran=%v (outcome %d), fastBinary ok=%v", what, ran, how, ok)
							}
							if !ok {
								if win[2] != (value{}) || s.steps != 1 {
									t.Fatalf("%s: a failed operation changed the frame or the steps", what)
								}
								continue
							}
							if s.steps != 3 {
								t.Fatalf("%s: steps are %d, want 3", what, s.steps)
							}
							switch {
							case branch && !stored:
								if taken := npc == 10; taken != want.boolean || npc != 10 && npc != 20 {
									t.Fatalf("%s: branch went to %d, fastBinary %+v", what, npc, want)
								}
							case win[2] != want:
								t.Fatalf("%s: chain %+v, fastBinary %+v", what, win[2], want)
							}
						}
					}
				}
			}
		}
	}
}

// TestFastCycles checks which operations fastCycles puts on a cycle: a
// straight line and a tail hanging off a loop are not, a self-loop, a loop
// through the alt of a Branch and of a Branch against a constant, and two
// loops sharing an operation are.
// TestVMFastEntriesNotDeclined pins that a chained loop is entered, not
// declined: floatloop builds arrays in temporaries before its foreach, and
// those registers hold the iterator's array inside the loop. A check list
// covering the whole function declined every one of its entries.
func TestVMFastEntriesNotDeclined(t *testing.T) {
	var src string
	for _, p := range quickSampledPrograms {
		if p.name == "floatloop" {
			src = p.src
		}
	}
	if src == "" {
		t.Fatal("floatloop is missing")
	}
	declined := 0
	fastDeclined = func() { declined++ }
	defer func() { fastDeclined = nil }()
	p := phpProgramWidth(t, src, 64)
	if chainEntries(p) == 0 {
		t.Fatal("floatloop has no chain entry")
	}
	if r := p.Run(vmConfig(t, 64)); r.Err != nil {
		t.Fatal(r.Err)
	}
	if declined != 0 {
		t.Fatalf("%d chain entries declined", declined)
	}
}

func TestFastCycles(t *testing.T) {
	op := func(code uint8, next, alt int32) fastOp { return fastOp{code: code, next: next, alt: alt} }
	ops := []fastOp{
		0:  op(fAdd, 1, -1),  // into the loop 1-2-3
		1:  op(fAdd, 2, -1),  // loop
		2:  op(fLtBr, 3, 5),  // loop; alt leaves to the tail
		3:  op(fJump, 1, -1), // loop, back edge
		4:  op(fInc, 4, -1),  // self-loop
		5:  op(fAdd, 6, -1),  // tail
		6:  op(fAdd, -1, -1), // tail, leaves the chain
		7:  op(fLtBr, 8, 9),  // two loops sharing 7: 7-8-7 and 7-9-7 (through alt)
		8:  op(fJump, 7, -1),
		9:  op(fJump, 7, -1),
		10: op(fAdd, 11, -1),
		11: op(fAdd, -1, -1),
		12: op(fEqBrI, -1, 13), // a Branch against a constant: the loop goes through its alt
		13: op(fAdd, 14, -1),
		14: op(fJump, 12, -1),
	}
	want := []bool{false, true, true, true, true, false, false, true, true, true, false, false, true, true, true}
	got := fastCycles(ops)
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("operation %d: on a cycle = %v, want %v", i, got[i], want[i])
		}
	}
}

// TestVMFastDeclinesSplitWindow checks the last guard on entering the
// chain: registers and locals that are not one block. The registers'
// slice can have room behind it by accident (append rounds a capacity
// up), so only the address of the first local tells the two apart.
func TestVMFastDeclinesSplitWindow(t *testing.T) {
	fn := &vmFunction{nvals: 12, locals: 1}
	regs := append([]value(nil), make([]value, 12)...)
	if cap(regs) < 13 {
		t.Skipf("the registers got capacity %d, with no room behind them", cap(regs))
	}
	f := &vmFrame{fn: fn, regs: regs, locals: make([]value, 1)}
	if _, how := (&vmState{}).runFast(f, 0); how != fastNone {
		t.Fatalf("the chain ran on a frame whose locals are another block (outcome %d)", how)
	}
}
