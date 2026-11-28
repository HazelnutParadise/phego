<?php
// The methods that resume a generator from PHP code.
function g() { echo "start\n"; $x = yield 1 => "a"; echo "got $x\n"; $y = yield 2 => "b"; echo "got $y\n"; return "r"; }
// next() on a generator that has not started runs it twice.
$a = g();
$a->next();
echo $a->key(), " ", $a->current(), "\n";
// current(), key() and valid() start it.
$b = g();
echo $b->valid() ? "valid" : "no", "\n";
echo $b->key(), "\n";
// send() before the first yield runs to it first.
$c = g();
echo $c->send("s1"), "\n";
echo $c->send("s2") ?? "null", "\n";
echo $c->getReturn(), "\n";
// throw() into a delegate that catches it and yields again.
function catcher() { while (true) { try { yield 1; } catch (Exception $e) { echo "inner caught ", $e->getMessage(), "\n"; yield 2; return 3; } } }
function delegator() { $r = yield from catcher(); echo "delegate returned $r\n"; yield 4; }
$d = delegator();
$d->current();
echo $d->throw(new Exception("t1")), "\n";
$d->next();
echo $d->current(), "\n";
// An exception from the delegate reaches the delegator, which ends.
function thrower() { yield 1; throw new LogicException("from delegate"); }
function delegator2() { try { yield from thrower(); } catch (LogicException $e) { echo "delegator caught ", $e->getMessage(), "\n"; } }
$e2 = delegator2();
foreach ($e2 as $v) { echo "v $v\n"; }
echo $e2->valid() ? "valid" : "done", "\n";
// An exception escapes send() into the caller's try with finally.
function boom() { yield 1; throw new RuntimeException("boom"); }
function caller() { $g = boom(); $g->current(); try { $g->send(0); } catch (RuntimeException $e) { echo "caller caught ", $e->getMessage(), "\n"; } finally { echo "caller finally\n"; } return $g; }
$g = caller();
echo $g->valid() ? "valid" : "done", "\n";
// Resuming a running generator from inside it.
function selfNext() { global $sn; yield 1; $sn->next(); yield 2; }
$sn = selfNext();
foreach ($sn as $v) { echo "v $v\n"; }
