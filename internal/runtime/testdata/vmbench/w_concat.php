<?php
// String concatenation: 2,000 rounds, each building two short strings from
// a literal and an integer and appending to a growing buffer.
function run() {
    $c = 0;
    $buf = '';
    for ($i = 0; $i < 2000; $i++) {
        $s = 'k' . $i;
        $t = $s . '-' . ($i % 10);
        $buf .= 'ab';
        if ($t !== $s) { $c += $i % 7; }
    }
    if ($buf === '') { return -1; }
    return $c;
}
return run();
