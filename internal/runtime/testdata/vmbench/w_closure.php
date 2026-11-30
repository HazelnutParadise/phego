<?php
// Closure calls with one captured variable: 2,000 calls.
function run() {
    $k = 3;
    $f = function ($x) use ($k) { return $x * $k; };
    $s = 0;
    for ($i = 0; $i < 2000; $i++) { $s += $f($i); }
    return $s;
}
return run();
