<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n}\n"; } }
// An exception nothing catches, thrown in a delegate that foreach resumed
// through its delegator: the trace lists the delegation chain.
function inner($n) { $d = new D($n); yield 1; throw new Exception("uncaught in inner"); }
function middle() { yield from inner(1); }
function outer() { $d = new D(2); yield 0; yield from middle(); }
function run() { $x = new D(3); foreach (outer() as $k => $v) { echo "$k => $v\n"; } }
run();
