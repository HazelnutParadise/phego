<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function g() { try { yield 1; yield 2; } finally { echo "finally start\n"; try { echo "in finally\n"; } finally { echo "inner finally\n"; } } }
$g = g(); $g->current(); unset($g); echo "after unset\n";
function h() { try { yield 1; } finally { echo "h finally\n"; yield 99; echo "after yield in finally\n"; } }
$h = h(); $h->current(); $h->next(); echo sh($h->current()), "\n"; unset($h); echo "after unset h\n";
function k() { foreach ([1,2,3] as $v) { try { yield $v; } finally { echo "k finally $v\n"; } } }
foreach (k() as $v) { if ($v == 2) break; echo "k $v\n"; }
echo "end\n";
