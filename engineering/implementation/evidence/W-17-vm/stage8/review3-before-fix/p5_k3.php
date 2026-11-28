<?php
class T { public $n; function __construct($n){$this->n=$n;} function __destruct(){ throw new Exception("T".$this->n); } }
function f(...$a){ return 1; }
function gen(){ f(1, f(new T("c"), yield 1)); } function w(){ $g=gen(); $g->current(); } try { w(); } catch(Exception $e){ echo $e->getTraceAsString(),"\n"; }
