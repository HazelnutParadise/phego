<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function leaf($n) { try { $x = yield "leaf$n"; echo "leaf$n got ", sh($x), "\n"; yield "leaf$n-2"; } catch (Exception $e) { echo "leaf$n caught ", $e->getMessage(), "\n"; yield "leaf$n-c"; } finally { echo "leaf$n finally\n"; } return "r$n"; }
function mid() { $a = yield from leaf(1); echo "mid a=$a\n"; try { $b = yield from leaf(2); echo "mid b=$b\n"; } catch (Exception $e) { echo "mid caught ", $e->getMessage(), "\n"; } return "m"; }
function top() { $m = yield from mid(); echo "top m=$m\n"; yield "top-end"; }
$g = top();
echo $g->current(), "\n";
echo $g->throw(new Exception("t1")), "\n";
echo sh($g->send("v")), "\n";
echo sh($g->current()), "\n";
echo sh($g->send("w")), "\n";
try { echo sh($g->throw(new Exception("t2"))), "\n"; } catch (Exception $e) { echo "esc ", $e->getMessage(), "\n"; }
echo sh($g->current()), "\n";
foreach ($g as $k => $v) echo "fe $k ", sh($v), "\n";
