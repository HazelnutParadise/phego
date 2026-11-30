<?php
// Recursion: fib(17) makes 5,167 calls.
function fib($n) { if ($n < 2) { return $n; } return fib($n - 1) + fib($n - 2); }
function run() { return fib(17); }
return run();
