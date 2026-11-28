<?php
// Each level's foreach resumes the generator below it.
function chain($n) { if ($n == 0) { yield 0; return; } foreach (chain($n - 1) as $v) { yield $v + 1; } }
$s = 0;
foreach (chain(2000) as $v) { $s += $v; }
echo $s, "\n";
// Recursive yield from: every resume reaches the innermost delegate.
function r($n) { if ($n > 0) { yield from r($n - 1); } yield $n; }
$s = 0;
$c = 0;
foreach (r(1500) as $v) { $s += $v; $c++; }
echo $c, " ", $s, "\n";
// A delegation chain whose delegates return values to their delegators.
function ret($n) { if ($n == 0) { yield 0; return 1; } $r = yield from ret($n - 1); yield $n; return $r + 1; }
$g = ret(500);
foreach ($g as $v) {}
echo $g->getReturn(), "\n";
// send and throw through a long chain.
function sink($n) { if ($n == 0) { while (true) { $x = yield; echo "sink $x\n"; } } yield from sink($n - 1); }
$g = sink(300);
$g->current();
$g->send("a");
$g->send("b");
try { $g->throw(new Exception("into the chain")); } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
echo $g->valid() ? "valid" : "done", "\n";
