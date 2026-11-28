<?php
class D { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "dtor {$this->n}\n"; } }
function f($a,$b=null){ return 1; }
function g(){ f(new D("o1"), f(new D("i1"), yield 1)); }
$g=g(); $g->current(); echo "end of script\n";
