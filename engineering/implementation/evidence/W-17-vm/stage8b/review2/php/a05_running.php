<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
function g() { global $g; try { $g->next(); } catch (Error $e) { echo "1: ", $e->getMessage(), "\n"; }
  try { $g->send(1); } catch (Error $e) { echo "2: ", $e->getMessage(), "\n"; }
  try { $g->throw(new Exception("x")); } catch (Error $e) { echo "3: ", $e->getMessage(), "\n"; }
  try { foreach ($g as $v) {} } catch (Error $e) { echo "4: ", $e->getMessage(), "\n"; }
  yield 1; yield 2; }
$g = g();
foreach ($g as $k => $v) echo "$k=>$v\n";
function inner() { global $o; try { $o->next(); } catch (Error $e) { echo "i1: ", $e->getMessage(), "\n"; } $x = yield 10; echo "x=", sh($x), "\n";
  try { $o->send("re"); } catch (Error $e) { echo "i2: ", $e->getMessage(), "\n"; } yield 11; }
function outer() { yield from inner(); yield 12; }
$o = outer();
foreach ($o as $k => $v) { echo "o $k=>$v\n"; }
$o = outer();
echo $o->current(), "\n"; echo sh($o->send("S")), "\n"; $o->next(); echo sh($o->valid()), "\n";
