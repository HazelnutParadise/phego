<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
function g() {
  for ($i = 0; $i < 5; $i++) {
    try { $x = yield $i; echo "recv ", sh($x), "\n"; }
    catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; $y = yield "after-catch-$i"; echo "recv2 ", sh($y), "\n"; }
    finally { echo "finally $i\n"; }
  }
  return 7;
}
$g = g();
echo sh($g->current()), "\n";
echo sh($g->throw(new Exception("e1"))), "\n";
echo sh($g->send("s1")), "\n";
echo sh($g->throw(new Exception("e2"))), "\n";
try { echo sh($g->throw(new Exception("e3"))), "\n"; } catch (Exception $e) { echo "e3 escaped: ", $e->getMessage(), "\n"; $g = g(); $g->current(); }
echo sh($g->next()), "\n";
echo sh($g->key()), sh($g->current()), "\n";
while ($g->valid()) { echo sh($g->send("loop")), "\n"; }
echo sh($g->getReturn()), "\n";
try { $g->throw(new Exception("closed")); } catch (Exception $e) { echo "outer caught ", $e->getMessage(), "\n"; }
