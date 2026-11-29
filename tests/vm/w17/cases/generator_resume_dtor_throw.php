<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n}\n"; throw new Exception("d{$this->n}"); } }
// A destructor throws while foreach has resumed the generator.
function gen() { $d = new D(1); yield 1; echo "after 1\n"; $d = null; echo "unreached\n"; yield 2; }
try { foreach (gen() as $v) { echo "v $v\n"; } } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
// The generator catches it itself and goes on.
function gen2() { try { $d = new D(2); yield 1; $d = null; } catch (Exception $e) { echo "in gen2 ", $e->getMessage(), "\n"; } yield 3; }
foreach (gen2() as $v) { echo "v $v\n"; }
// While send resumes it.
function gen3() { $x = yield 1; echo "got $x\n"; $d = new D(3); unset($d); yield 2; }
$g = gen3();
$g->current();
try { $g->send("s"); } catch (Exception $e) { echo "caught ", $e->getMessage(), " valid=", $g->valid() ? "yes" : "no", "\n"; }
// In a delegate: the delegator catches it.
function inner() { $d = new D(4); yield 1; $d = null; yield 2; }
function outer() { try { yield from inner(); } catch (Exception $e) { echo "outer caught ", $e->getMessage(), "\n"; } yield 5; }
foreach (outer() as $k => $v) { echo "$k => $v\n"; }
// The value the generator yielded is replaced by the next yield.
function gen5() { yield new D(6); yield 7; }
try { foreach (gen5() as $v) { echo "loop\n"; } } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
// While next() resumes it, inside a finally of the caller.
function gen6() { $d = new D(8); yield 1; $d = null; yield 2; }
function call6() { $g = gen6(); $g->current(); try { $g->next(); } finally { echo "caller finally\n"; } }
try { call6(); } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
echo "end\n";
