<?php
// The errors a method of Generator raises itself: the trace starts at the
// method's frame.
function g() { yield 1; yield 2; }
$a = g();
$a->next();
try { $a->rewind(); } catch (Exception $e) { echo $e::class, ": ", $e->getMessage(), " line ", $e->getLine(), "\n", $e->getTraceAsString(), "\n"; }
try { $a->getReturn(); } catch (Exception $e) { echo $e::class, ": ", $e->getMessage(), " line ", $e->getLine(), "\n", $e->getTraceAsString(), "\n"; }
function selfSend() { global $y; echo "in selfSend\n"; $y->send(1); yield 1; }
$y = selfSend();
try { $y->current(); } catch (Error $e) { echo $e::class, ": ", $e->getMessage(), " line ", $e->getLine(), "\n", $e->getTraceAsString(), "\n"; }
function selfThrow() { global $z; yield 1; $z->throw(new Exception("in")); }
$z = selfThrow();
try { foreach ($z as $v) { echo "v $v\n"; } } catch (Error $e) { echo $e::class, ": ", $e->getMessage(), " line ", $e->getLine(), "\n", $e->getTraceAsString(), "\n"; }
function selfValid() { global $w; yield 1; echo $w->valid() ? "valid\n" : "no\n"; echo $w->current(), " ", $w->key(), "\n"; yield 2; }
$w = selfValid();
foreach ($w as $v) { echo "v $v\n"; }
function inner() { global $o; yield 1; $o->next(); }
function outer() { yield from inner(); }
$o = outer();
try { foreach ($o as $v) { echo "o $v\n"; } } catch (Error $e) { echo $e::class, ": ", $e->getMessage(), " line ", $e->getLine(), "\n", $e->getTraceAsString(), "\n"; }
