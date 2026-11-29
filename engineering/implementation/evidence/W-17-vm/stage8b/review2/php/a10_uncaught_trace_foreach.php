<?php
class C { function gen() { yield 1; yield 2; throw new Exception("in method gen"); } }
function walk() { foreach ((new C)->gen() as $v) echo $v, "\n"; }
walk();
