<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
class D { function __construct(public $n) {} function __destruct() { echo "D{$this->n} dtor\n"; } }
function g() { for ($i = 0; $i < 3; $i++) yield new D($i) => new D("v$i"); }
foreach (g() as $k => $v) { echo "body {$k->n} {$v->n}\n"; }
echo "--\n";
$g = g();
echo $g->current()->n, "\n";
$g->next();
echo $g->key()->n, "\n";
$x = $g->send(1); echo $x->n, "\n"; $x = null;
echo "end\n";
