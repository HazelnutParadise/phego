<?php
// The methods of an Iterator a generator yields from run with the
// generator's frame current: an exception they throw is thrown into the
// generator at its yield from, and their backtrace shows the generator.
class It implements Iterator {
    public $i = 0;
    function __construct(public $where) {}
    function current(): mixed { if ($this->where == 'trace') { echo (new Exception)->getTraceAsString(), "\n"; } if ($this->where == 'c' && $this->i == 1) { throw new Exception("current"); } return $this->i; }
    function key(): mixed { if ($this->where == 'k' && $this->i == 1) { throw new Exception("key"); } return $this->i; }
    function next(): void { $this->i++; if ($this->where == 'n' && $this->i == 1) { throw new Exception("next"); } }
    function rewind(): void {}
    function valid(): bool { if ($this->where == 'v' && $this->i == 1) { throw new Exception("valid"); } return $this->i < 3; }
}
function g($w) { try { yield from new It($w); } catch (Exception $e) { echo "g caught ", $e->getMessage(), "\n"; } finally { echo "g finally\n"; } yield 'end'; }
foreach (['c', 'k', 'v', 'n'] as $w) {
    try { foreach (g($w) as $k => $v) { echo "$w: $k => $v\n"; } } catch (Exception $e) { echo "main caught ", $e->getMessage(), "\n"; }
}
function h() { yield from new It('n'); }
try { foreach (h() as $v) { echo "h $v\n"; } } catch (Exception $e) { echo "main caught ", $e->getMessage(), "\n", $e->getTraceAsString(), "\n"; }
function t() { yield from new It('trace'); }
foreach (t() as $v) { echo "t $v\n"; }
$x = t();
$x->current();
$x->next();
function sent() { $r = yield from new It('c'); echo "unreached\n"; }
$s = sent();
echo $s->current(), "\n";
try { $s->send('x'); } catch (Exception $e) { echo "send: ", $e->getMessage(), " valid=", $s->valid() ? "yes" : "no", "\n"; }
