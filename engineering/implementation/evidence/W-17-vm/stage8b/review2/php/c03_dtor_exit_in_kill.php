<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class T { function __construct(public $n) {} function __destruct() { echo "~T{$this->n}\n"; if ($this->n == 2) exit(4); } }
function g() { for ($i = 0; $i < 5; $i++) yield new T($i); }
foreach (g() as $v) { echo "v{$v->n}\n"; }
echo "unreachable\n";
