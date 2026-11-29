<?php
// Calls of a user function with two arguments: 2,000 calls.
function add($a, $b) { return $a + $b; }
function run() {
    $s = 0;
    for ($i = 0; $i < 2000; $i++) { $s = add($s, $i); }
    return $s;
}
return run();
