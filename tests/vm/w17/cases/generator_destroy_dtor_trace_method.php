<?php
class T { public $n; function __construct($n){$this->n=$n;} function __destruct(){ throw new Exception("T".$this->n); } }
function f(...$a){ return 1; }
class M { function m($a){} } function gen(){ (new M)->m(new T("c"), yield 1); } $g=gen(); $g->current(); try { $g=null; } catch(Exception $e){ echo $e->getTraceAsString(),"\n"; }
