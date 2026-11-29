<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function g() { try { yield 1; } catch (Exception $e) { throw new RuntimeException("wrapped", 0, $e); } }
function call($g) { return $g->throw(new LogicException("orig")); }
$g = g(); $g->current();
try { call($g); } catch (RuntimeException $e) { echo $e->getMessage(), " prev=", $e->getPrevious()->getMessage(), "\n", $e->getTraceAsString(), "\n"; }
$g = g(); $g->current();
call($g);
