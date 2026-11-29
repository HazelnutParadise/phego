<?php
function rec($n) { if ($n == 0) { yield 0; return; } foreach (rec($n - 1) as $v) yield $v + 1; }
$c = 0; foreach (rec(8000) as $v) $c = $v; echo "c=$c\n";
