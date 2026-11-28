<?php
class D { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "d:{$this->n}\n"; } }
class T { public $n; function __construct($n){$this->n=$n;} function __destruct(){ echo "t:{$this->n}\n"; throw new Exception("T".$this->n); } }
function f(...$a){ return 1; }
function gen(){ try { f(new T("c"), yield 1); } finally { echo "fin\n"; throw new Exception("F"); } } $g=gen(); $g->current(); try { unset($g); } catch(Exception $e){ echo "c:",$e->getMessage(),"|",$e->getPrevious()?->getMessage(),"\n"; } echo "end\n";
