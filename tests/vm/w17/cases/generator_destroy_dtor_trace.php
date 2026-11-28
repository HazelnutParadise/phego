<?php
class T { public $n; function __construct($n){$this->n=$n;} function __destruct(){ throw new Exception("T".$this->n); } }
function f(...$a){ return 1; }
function gen(){ f(new T("c"), yield 1); } $g=gen(); $g->current(); try { unset($g); } catch(Exception $e){ echo $e->getTraceAsString(),"\n"; }
