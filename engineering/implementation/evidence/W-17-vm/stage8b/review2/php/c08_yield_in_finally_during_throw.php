<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function g() { try { yield 1; throw new Exception("t"); } finally { echo "fin1\n"; $x = yield 2; echo "fin x=", sh($x), "\n"; } }
$g = g();
echo $g->current(), "\n";
echo sh($g->send("a")), "\n";
try { echo sh($g->send("b")), "\n"; } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
echo sh($g->valid()), "\n";
foreach (g() as $v) { echo "fe $v\n"; }
