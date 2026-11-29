<?php
function recm($n) { if ($n == 0) { yield 0; return; } $g = recm($n - 1); while ($g->valid()) { yield $g->current() + 1; $g->next(); } }
$c = 0; foreach (recm(8000) as $v) $c = $v; echo "cm=$c\n";
function recs($n) { if ($n == 0) { $x = yield 0; while (true) { $x = yield $x; } } $g = recs($n - 1); $g->current(); $v = yield; while (true) { $v = yield $g->send($v); } }
$g = recs(8000); $g->current(); echo $g->send(5), " ", $g->send(6), "\n";
