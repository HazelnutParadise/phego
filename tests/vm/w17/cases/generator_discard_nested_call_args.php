<?php
class D { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "dtor {$this->n}\n"; } }
function f($a,$b,$c=null){ echo "f {$a->n}\n"; return new D("r"); }
function g(){ $l=new D("local"); $r = f(new D("o1"), f(new D("i1"), yield 1, new D("i2")), yield 2); echo "done\n"; }
$g=g(); $g->current(); $g->send(1); echo "at2\n"; unset($g); echo "e1\n";
$g=g(); $g->current(); $g->send(1); $g->send(2); echo "e2\n";
$g=g(); $g->current(); echo "d0\n"; unset($g); echo "e3\n";
