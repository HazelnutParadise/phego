<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
class D { function __construct(public $n, public $g) {} function __destruct() { echo "dtor {$this->n} -> "; try { echo sh($this->g->send("from-dtor-{$this->n}")), "\n"; } catch (Throwable $e) { echo $e::class, ": ", $e->getMessage(), "\n"; } } }
function g() { $i = 0; while ($i < 12) { $x = yield new D($i, GLOBALS_gg()); echo "  gen got ", sh($x), " at $i\n"; $i++; } return "done"; }
function GLOBALS_gg() { global $gg; return $gg; }
$gg = null;
$gg = g();
$r = $gg->current();
$r = $gg->send("a");
$r = $gg->send("b");
$r = $gg->next();
$r = $gg->send("c");
echo "end\n";
$r = null;
echo sh($gg->valid()), "\n";
