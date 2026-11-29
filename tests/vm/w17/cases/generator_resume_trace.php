<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n}\n", (new Exception)->getTraceAsString(), "\n"; } }
// Destructors run while a resume is under way: the backtrace shows the
// generator's frame and what resumed it.
function gen() { yield new D(1); $x = new D(2); $x = null; yield 2; yield new D(3); }
foreach (gen() as $v) { echo "loop\n"; }
echo "--\n";
$g = gen();
$g->current();
$g->next();
$g->send(1);
$g = null;
echo "--\n";
function outer() { yield from gen(); }
foreach (outer() as $v) { echo "outer loop\n"; }
echo "--\n";
// A function the generator calls sees it as its caller.
function show() { echo (new Exception)->getTraceAsString(), "\n"; }
function calls() { show(); $x = yield 1; show(); yield 2; }
foreach (calls() as $v) {}
$g = calls();
$g->current();
$g->send("x");
function wrap() { yield 0; yield from calls(); }
$w = wrap();
foreach ($w as $v) {}
