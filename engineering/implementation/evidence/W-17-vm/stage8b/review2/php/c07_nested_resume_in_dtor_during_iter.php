<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class D { function __construct(public $n, public $g) {} function __destruct() { echo "D{$this->n} dtor\n"; foreach ($this->g as $k => $v) { echo "  inner $k=>$v\n"; if ($k > 1) break; } } }
function counter() { $i = 0; while (true) yield $i++; }
function src($c) { for ($i = 0; $i < 3; $i++) yield new D($i, $c); }
$c = counter();
foreach (src($c) as $v) { echo "body {$v->n}\n"; }
$v = null;
echo "end ", $c->current(), "\n";
