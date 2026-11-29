<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function leaf() { $x = yield 1; yield $x; return "L"; }
function chain($n) { if ($n == 0) return yield from leaf(); $r = yield from chain($n - 1); return $r . "."; }
$g = chain(3000);
echo $g->current(), "\n"; echo $g->send("S"), "\n"; $g->next(); echo sh($g->valid()), " ", strlen_($g->getReturn()), "\n";
function strlen_($s) { $n = 0; while (isset($s[$n])) $n++; return $n; }
$t = 0; foreach (chain(2000) as $v) $t++; echo "t=$t\n";
function rec($n) { if ($n == 0) { yield 0; return; } foreach (rec($n - 1) as $v) yield $v; }
$c = 0; foreach (rec(1500) as $v) $c++; echo "c=$c\n";
function recm($n) { if ($n == 0) { yield 0; return; } $g = recm($n - 1); while ($g->valid()) { yield $g->current(); $g->next(); } }
$c = 0; foreach (recm(1500) as $v) $c++; echo "cm=$c\n";
