<?php
// foreach over a generator: 2,000 elements, each one resume and one yield.
function gen($n) { for ($i = 0; $i < $n; $i++) { yield $i => $i; } }
function run() { $s = 0; foreach (gen(2000) as $k => $v) { $s += $v; } return $s; }
return run();
