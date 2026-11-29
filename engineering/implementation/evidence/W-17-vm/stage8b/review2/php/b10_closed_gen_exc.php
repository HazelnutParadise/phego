<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
function inner() { yield 1; throw new Exception("inner dies"); }
function outer($i) { try { $r = yield from $i; echo "r=", sh($r), "\n"; } catch (Throwable $e) { echo "outer caught ", $e::class, ": ", $e->getMessage(), "\n"; yield "o-after"; } }
$i = inner(); $o = outer($i); echo $o->current(), "\n";
try { $i->next(); } catch (Exception $e) { echo "direct caught ", $e->getMessage(), "\n"; }
echo sh($o->valid()), "\n";
echo sh($o->current()), "\n";
$o->next(); echo sh($o->valid()), "\n";
$i = inner(); $o = outer($i); $o->current();
try { $i->next(); } catch (Exception $e) { echo "direct caught2\n"; }
try { echo sh($o->send("x")), "\n"; } catch (Throwable $e) { echo "send: ", $e->getMessage(), "\n"; }
$i = inner(); $o = outer($i); $o->current();
try { $i->next(); } catch (Exception $e) { echo "direct caught3\n"; }
try { $o->next(); echo sh($o->current()), "\n"; } catch (Throwable $e) { echo "next: ", $e->getMessage(), "\n"; }
