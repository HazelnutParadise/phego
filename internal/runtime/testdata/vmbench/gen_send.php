<?php
// A send loop: 2,000 sends, each one resume and one yield.
function acc() { $s = 0; while (true) { $v = yield $s; $s += $v; } }
function run() { $g = acc(); $g->current(); for ($i = 0; $i < 2000; $i++) { $g->send($i); } return $g->current(); }
return run();
