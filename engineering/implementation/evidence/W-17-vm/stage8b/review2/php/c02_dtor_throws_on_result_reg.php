<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class T { function __construct(public $n) {} function __destruct() { echo "~T{$this->n}\n"; if ($this->n == 1) throw new Exception("dtor{$this->n}"); } }
function g() { $x = yield new T(0); $x = yield new T(1); $x = yield new T(2); yield new T(3); }
$g = g();
$r = $g->current();
try { $r = $g->send("a"); echo "1 ok\n"; $r = $g->send("b"); echo "2 ok\n"; $r = $g->send("c"); echo "3 ok\n"; } catch (Exception $e) { echo "caught ", $e->getMessage(), " cur=", $g->current()->n, "\n"; }
$r = null;
echo "end\n";
