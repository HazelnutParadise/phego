<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class It implements Iterator { private $i = 0; function current(): mixed { return "it" . $this->i; } function key(): mixed { return $this->i; } function next(): void { global $g; echo "It::next\n"; if ($this->i == 1) { try { $g->send("from-it"); } catch (Error $e) { echo "It: ", $e->getMessage(), "\n"; } } $this->i++; } function rewind(): void { echo "It::rewind\n"; } function valid(): bool { return $this->i < 3; } }
function a() { $x = yield 0; echo "a x=", sh($x), "\n"; $r = yield from [1, 2, 3]; echo "a r=", sh($r), "\n"; try { yield from new It; } catch (Exception $e) { echo "a caught ", $e->getMessage(), "\n"; } $y = yield 9; echo "a y=", sh($y), "\n"; return "A"; }
$g = a();
echo sh($g->current()), "\n";
echo sh($g->send("s0")), " k=", sh($g->key()), "\n";
echo sh($g->send("s1")), " k=", sh($g->key()), "\n";
$g->next(); echo sh($g->current()), " k=", sh($g->key()), "\n";
echo sh($g->send("s2")), "\n";
echo sh($g->send("s3")), "\n";
echo sh($g->send("s4")), "\n";
echo sh($g->throw(new Exception("into-it"))), "\n";
echo sh($g->send("last")), " valid=", sh($g->valid()), " ret=", $g->getReturn(), "\n";
$g = a(); $g->current(); $g->next();
echo sh($g->throw(new Exception("into-array"))), "\n";
