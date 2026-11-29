<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class It implements Iterator { private $i = 0; function current(): mixed { return $this->i; } function key(): mixed { return $this->i; } function next(): void { $this->i++; if ($this->i == 2) throw new Exception("next throws"); } function rewind(): void {} function valid(): bool { return $this->i < 4; } }
function g() { try { yield from new It; } catch (Exception $e) { echo "g caught ", $e->getMessage(), "\n"; yield "after"; } }
foreach (g() as $k => $v) echo "$k => $v\n";
$g = g(); echo $g->current(), "\n"; $g->next(); echo sh($g->current()), "\n"; $g->next(); echo sh($g->current()), "\n"; $g->next(); echo sh($g->valid()), "\n";
