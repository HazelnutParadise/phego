<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class D { function __construct(public $n) {} function __destruct() { echo "D{$this->n} dtor\n"; global $gens; if (isset($gens[$this->n])) { $gg = $gens[$this->n]; foreach ($gg as $v) echo "  dtor foreach $v\n"; } } }
function g($n) { yield $n; yield $n + 1; }
$gens = [1 => g(100), 2 => g(200)];
function src() { $i = 0; while ($i < 4) { yield new D($i++); } }
$src = src();
$x = $src->current();
$x = $src->send("a");
$x = $src->send("b");
$x = null;
echo "end\n";
