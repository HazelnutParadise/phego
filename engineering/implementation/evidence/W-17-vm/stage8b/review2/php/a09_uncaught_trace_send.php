<?php
function g() { $x = yield 1; if ($x) throw new RuntimeException("sent $x"); }
function f($g) { return $g->send("v"); }
$g = g();
$g->current();
echo f($g);
