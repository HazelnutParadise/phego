<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; if ($v instanceof D) return "D" . $v->n; return "(" . $v . ")"; }
function inner() { $a = yield 1; echo "inner a=", sh($a), "\n"; $b = yield 2; echo "inner b=", sh($b), "\n"; $c = yield 3; echo "inner c=", sh($c), "\n"; return "iret"; }
function outer($in) { $r = yield from $in; echo "outer r=$r\n"; $z = yield "o1"; echo "outer z=", sh($z), "\n"; return "oret"; }
$in = inner();
$out = outer($in);
echo sh($out->current()), "\n";
echo sh($in->send("direct-1")), "\n";
echo sh($out->current()), sh($out->key()), "\n";
echo sh($out->send("via-outer")), "\n";
echo sh($in->send("direct-2")), "\n";
echo sh($in->valid()), "\n"; try { echo sh($in->getReturn()), "\n"; } catch (Exception $e) { echo "gr: ", $e->getMessage(), "\n"; }
echo sh($out->current()), "\n";
echo sh($out->send("z!")), "\n";
try { echo sh($out->getReturn()), "\n"; } catch (Exception $e) { echo "gr2: ", $e->getMessage(), "\n"; }
$in2 = inner(); $out2 = outer($in2);
$out2->current();
try { $in2->throw(new Exception("into-inner")); } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
echo sh($in2->valid()), sh($out2->valid()), "\n";
try { echo sh($out2->current()), "\n"; } catch (Throwable $e) { echo $e::class, ": ", $e->getMessage(), "\n"; }
echo sh($out2->valid()), "\n";
$in3 = inner(); $out3 = outer($in3); $out3->current();
echo sh($in3->send("x")), sh($in3->send("y")), "\n";
echo sh($out3->send("q")), "\n";
echo sh($out3->current()), "\n";
