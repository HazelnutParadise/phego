<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class T { function __destruct() { echo "~T exit\n"; exit(2); } }
function g() { $t = new T; try { yield 1; return 2; } finally { echo "g finally\n"; } }
function h() { try { foreach (g() as $v) echo "v=$v\n"; } finally { echo "h finally\n"; } }
h();
echo "unreachable\n";
