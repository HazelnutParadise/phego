<?php
// Method calls with property reads and writes: 2,000 rounds of one call
// that reads two properties and writes one, and one property read.
class Counter {
    public $n = 0;
    private $step;
    function __construct($step) { $this->step = $step; }
    function add($x) { $this->n = $this->n + $x * $this->step; return $this->n; }
}
function run() {
    $c = new Counter(2);
    $s = 0;
    for ($i = 0; $i < 2000; $i++) {
        $c->add($i);
        $s = ($s + $c->n) % 1000003;
    }
    return $s;
}
return run();
