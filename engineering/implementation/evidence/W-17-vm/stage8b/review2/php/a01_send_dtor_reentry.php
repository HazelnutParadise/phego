<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
class D { function __construct(public $n, public $g = null) {} function __destruct() { echo "dtor {$this->n}\n"; if ($this->g) { try { echo "  in dtor next: "; $this->g->next(); echo sh($this->g->current()), "\n"; } catch (Throwable $e) { echo $e::class, ": ", $e->getMessage(), "\n"; } } } }
function g() { $i = 0; while (true) { $x = yield $i++; echo "got ", sh($x), "\n"; if ($i > 6) return 99; } }
$g = g();
$g->current();
for ($k = 0; $k < 4; $k++) { $r = $g->send(new D($k, $k == 2 ? $g : null)); echo "send -> ", sh($r), "\n"; }
$r = null;
echo sh($g->valid()), "\n";
