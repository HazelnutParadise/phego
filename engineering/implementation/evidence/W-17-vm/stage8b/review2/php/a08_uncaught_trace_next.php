<?php
function inner() { yield 1; throw new LogicException("boom"); }
function outer() { yield from inner(); }
function drive($g) { $g->current(); $g->next(); }
drive(outer());
