<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function g() { echo "start\n"; yield 1; yield 2; }
$g = g(); $g->rewind(); $g->rewind(); echo $g->current(), "\n"; $g->rewind(); $g->next();
try { $g->rewind(); } catch (Exception $e) { echo "rw: ", $e->getMessage(), "\n"; }
$g = g(); foreach ($g as $v) { echo "a$v\n"; break; } foreach ($g as $v) { echo "b$v\n"; break; }
$g = g(); echo $g->key(), "\n"; foreach ($g as $k => $v) echo "c$k$v\n";
function o() { yield from g(); }
$o = o(); $o->rewind(); echo $o->current(), "\n"; $o->rewind(); $o->next(); try { $o->rewind(); } catch (Exception $e) { echo "orw: ", $e->getMessage(), "\n"; }
$o = o(); foreach ($o as $v) { echo "d$v\n"; } try { foreach ($o as $v) {} } catch (Exception $e) { echo "ofe: ", $e->getMessage(), "\n"; }
