<?php
class D { public $n; public $g; function __construct($n){$this->n=$n;} function __destruct(){ echo "dtor {$this->n}\n"; } }
function f($a,$b=null){ return 1; }
function g($d){ f(new D("o1"), f(new D("i1"), yield 1)); }
$d=new D("cyc"); $g=g($d); $d->g=$g; $g->current(); unset($g,$d); echo "after\n";
