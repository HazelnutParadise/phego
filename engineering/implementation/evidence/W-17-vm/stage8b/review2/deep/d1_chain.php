<?php
function leaf() { $x = yield 1; yield $x; return 0; }
function chain($n) { if ($n == 0) return yield from leaf(); $r = yield from chain($n - 1); return $r + 1; }
$g = chain(20000);
echo $g->current(), "\n"; echo $g->send("S"), "\n"; $g->next(); echo $g->valid() ? "v" : "nv", " ", $g->getReturn(), "\n";
