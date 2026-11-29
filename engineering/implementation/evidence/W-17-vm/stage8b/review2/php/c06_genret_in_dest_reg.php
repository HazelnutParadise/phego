<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class D { function __construct(public $n) {} function __destruct() { echo "D{$this->n} dtor\n"; } }
function g() { $x = yield 1; echo "x=", ($x instanceof D ? "D{$x->n}" : sh($x)), "\n"; $x = yield 2; echo "x2\n"; return new D("ret"); }
$g = g();
$a = $g->send(new D("s1"));
$a = $g->send(new D("s2"));
echo "a=", sh($a), "\n";
$r = $g->getReturn(); echo "r={$r->n}\n";
$g = null; echo "g null\n"; $r = null; echo "end\n";
