<?php
class D { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "dtor {$this->n}\n"; } }
class C { function m($a,$b=null){} }
function f($a,$b=null,$c=null){ return 1; }
function g(){ $c=new C; $c->m(new D("o1"), f(new D("i1"), yield 1)); }
$g=g(); $g->current(); unset($g); echo "e\n";
function h(){ $c=new C; f(new D("o1"), $c->m(new D("i1"), yield 1)); }
$g=h(); $g->current(); unset($g); echo "e2\n";
