<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function inner() { echo "inner start\n"; $x = yield 1; echo "inner x=", sh($x), "\n"; yield 2; return 3; }
function outer($i) { echo "outer start\n"; $r = yield from $i; echo "outer r=$r\n"; }
$i = inner(); echo $i->current(), "\n";
$o = outer($i);
echo $o->current(), "\n";
echo sh($o->send("S")), "\n";
$i2 = inner(); $i2->current(); $i2->next(); $i2->next();
$o2 = outer($i2); foreach ($o2 as $k => $v) echo "o2 $k $v\n";
$i3 = inner(); $i3->current();
$o3 = outer($i3); $o3->next(); echo sh($o3->current()), "\n";
$i4 = inner(); $i4->current(); $o4 = outer($i4); $o4->current(); $i4->next(); $i4->next(); echo sh($o4->current()), "\n"; $o4->next(); echo sh($o4->valid()), "\n";
