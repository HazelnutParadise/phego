<?php
class D { function __construct(public $n) {} function __destruct() { echo "~D{$this->n}\n"; } }
function gen($n) { $d = new D($n); try { for ($i = 0; ; $i++) { yield $i; } } finally { echo "finally $n\n"; } }
// The generator is discarded when its foreach is left: by break, return,
// an exception, or after the variable that named it was dropped.
foreach (gen(1) as $v) { if ($v == 2) { break; } echo "v $v\n"; }
echo "after break\n";
function f() { foreach (gen(2) as $v) { if ($v == 1) { return "ret"; } } }
echo f(), "\n";
try { foreach (gen(3) as $v) { if ($v == 1) { throw new Exception("x"); } } } catch (Exception $e) { echo "caught\n"; }
$g = gen(4);
foreach ($g as $v) { if ($v == 1) { $g = null; echo "dropped var\n"; } if ($v == 3) { break; } }
echo "after drop\n";
// A foreach over the generator inside its own body.
function selfIter() { global $s; echo "start\n"; foreach ($s as $v) { echo "never\n"; } yield 1; }
$s = selfIter();
try { foreach ($s as $v) { echo "v $v\n"; } } catch (Error $e) { echo $e::class, ": ", $e->getMessage(), "\n"; }
$s = null;
// The generator's own Generator object is the last owner of a closure
// that a foreach inside it drops.
function owner() { $c = function () { yield 1; yield 2; }; foreach ($c() as $v) { $c = null; echo "c $v\n"; } yield 9; }
foreach (owner() as $v) { echo "owner $v\n"; }
echo "end\n";
