<?php
function sh($v) { if ($v === null) return "NULL"; if ($v === true) return "true"; if ($v === false) return "false"; return "(" . $v . ")"; }
class T { function __construct(public $n) {} function __destruct() { echo "~T{$this->n}\n"; throw new Exception("dtor{$this->n}"); } }
function g() { $t = new T(1); yield 1; yield 2; return 5; }
try { foreach (g() as $v) echo "v=$v\n"; echo "after loop\n"; } catch (Exception $e) { echo "caught ", $e->getMessage(), "\n"; }
$g = g();
try { $g->current(); $g->next(); $g->next(); echo "valid ", sh($g->valid()), "\n"; } catch (Exception $e) { echo "caught2 ", $e->getMessage(), " valid=", sh($g->valid()), "\n"; }
try { echo sh($g->getReturn()), "\n"; } catch (Exception $e) { echo "gr ", $e->getMessage(), "\n"; }
function o() { $r = yield from g(); echo "o r=$r\n"; yield 3; }
try { foreach (o() as $v) echo "o v=$v\n"; } catch (Exception $e) { echo "caught3 ", $e->getMessage(), "\n"; }
