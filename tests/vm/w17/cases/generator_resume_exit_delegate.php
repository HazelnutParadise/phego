<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n}\n"; } }
// exit inside a delegate that foreach resumed through its delegator: no
// finally block runs, and the objects go at shutdown.
function inner() { $d = new D(1); try { yield 1; echo "inner resumed\n"; exit("bye\n"); } finally { echo "no finally\n"; } }
function outer() { $d = new D(2); try { yield from inner(); } finally { echo "no outer finally\n"; } }
$x = new D(3);
function run() { $y = new D(4); foreach (outer() as $v) { echo "v $v\n"; } }
run();
