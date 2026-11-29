<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
class D { function __construct(public $n) {} function __destruct() { echo "D{$this->n} dtor\n"; } }
function g($n) { $d = new D($n); try { yield 1; yield 2; } finally { echo "finally $n\n"; } }
$g = g(1); $g->current(); $g = null; echo "--\n";
$g = g(2); foreach ($g as $v) { break; } unset($g); echo "--\n";
foreach (g(3) as $v) { echo "v=$v\n"; break; } echo "--\n";
function outer() { $d = new D("o"); try { yield from g(4); } finally { echo "outer finally\n"; } }
$o = outer(); $o->current(); $o->next(); unset($o); echo "--\n";
$o = outer(); foreach ($o as $v) { echo "o v=$v\n"; } echo "end\n";
