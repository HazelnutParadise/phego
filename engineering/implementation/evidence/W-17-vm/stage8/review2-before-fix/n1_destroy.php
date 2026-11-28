<?php
class D { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "dtor {$this->n}\n"; } }
function f($a,$b=null,$c=null){ return 1; }
function g(){ f(new D("o1"), new D("o2"), f(new D("i1"), new D("i2"), yield 1)); }
$g=g(); $g->current(); unset($g); echo "e\n";
