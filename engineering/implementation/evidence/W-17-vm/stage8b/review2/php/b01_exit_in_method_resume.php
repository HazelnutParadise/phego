<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class D { function __destruct() { echo "D dtor\n"; } }
function g() { $d = new D; try { $x = yield 1; echo "x=$x\n"; exit(3); } finally { echo "never\n"; } }
$g = g(); echo $g->current(), "\n";

$g->send("s");
echo "unreachable\n";
