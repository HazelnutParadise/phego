<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
class AI implements Iterator { private $i = 0; function __construct(private $a) {} function current(): mixed { return $this->a[$this->i]; } function key(): mixed { return $this->i; } function next(): void { $this->i++; } function rewind(): void { $this->i = 0; } function valid(): bool { return isset($this->a[$this->i]); } }
function a() { yield 1; yield 'k' => 2; yield from [3, 'x' => 4]; yield from new AI([5, 6]); $r = yield from b(); echo "b returned $r\n"; return 9; }
function b() { yield 7; yield from [8]; return "B"; }
foreach (a() as $k => $v) echo "$k => $v\n";
function &r() { $x = 1; while ($x < 4) { yield $x; } }
foreach (r() as &$v) { echo "r $v\n"; $v++; }
unset($v);
$g = a();
foreach ($g as $v) { if ($v == 4) break; }
echo "after break: ", $g->current(), "\n";
foreach ($g as $v) { echo "resume $v\n"; }
echo sh($g->getReturn()), "\n";
function nest($d) { if ($d == 0) { yield $d; return; } foreach (nest($d - 1) as $v) yield $v; yield $d; }
foreach (nest(6) as $v) echo $v; echo "\n";
