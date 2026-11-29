<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function g() { yield 1; undefined_fn(); yield 2; }
function h() { try { foreach (g() as $v) echo "v=$v\n"; } finally { echo "h finally\n"; } }
h();
