<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function inner() { yield 1; echo "inner exits\n"; exit("bye\n"); }
function outer() { try { yield from inner(); } finally { echo "outer finally\n"; } }
foreach (outer() as $v) echo "v=$v\n";
