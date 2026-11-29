<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
function g1() { try { yield 1; return "r1"; } finally { echo "f1\n"; } }
function g2() { try { yield 1; return "r2"; } finally { echo "f2\n"; return "r2b"; } }
function g3() { try { yield 1; return "r3"; } finally { echo "f3\n"; throw new Exception("from finally"); } }
function g4() { try { try { yield 1; return "r4"; } finally { echo "f4a\n"; yield "in-finally"; echo "f4b\n"; } } finally { echo "f4c\n"; } }
foreach ([ 'g1', 'g2', 'g3', 'g4' ] as $fn) {
  $g = $fn();
  try {
    foreach ($g as $k => $v) echo "$fn $k=>$v\n";
    echo "$fn ret=", sh($g->getReturn()), "\n";
  } catch (Exception $e) { echo "$fn caught ", $e->getMessage(), "\n"; }
  $g = $fn();
  try { $g->current(); echo sh($g->next()), "\n"; echo sh($g->valid()), "\n"; if ($g->valid()) { echo sh($g->current()), "\n"; $g->next(); } echo "$fn ret2=", sh($g->getReturn()), "\n"; }
  catch (Exception $e) { echo "$fn caught2 ", $e->getMessage(), "\n"; }
}
