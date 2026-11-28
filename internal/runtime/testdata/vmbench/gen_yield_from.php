<?php
// foreach over a generator that yields from another one (two levels):
// 2,000 elements, each resume reaching the inner generator.
function inner($n) { for ($i = 0; $i < $n; $i++) { yield $i => $i; } }
function outer($n) { return yield from inner($n); }
function run() { $s = 0; foreach (outer(2000) as $k => $v) { $s += $v; } return $s; }
return run();
