<?php
// The same walk over an array of 2,000 elements, for comparison: what the
// loop costs without a generator.
function arr($n) { $a = []; for ($i = 0; $i < $n; $i++) { $a[$i] = $i; } return $a; }
function run() { $a = arr(2000); $s = 0; foreach ($a as $k => $v) { $s += $v; } return $s; }
return run();
