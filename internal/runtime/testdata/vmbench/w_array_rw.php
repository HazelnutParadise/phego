<?php
// Packed array writes and reads by integer key: 2,000 appends, then 2,000
// rounds of one read and one write of the same array.
function run() {
    $a = [];
    for ($i = 0; $i < 2000; $i++) { $a[] = $i; }
    $s = 0;
    for ($i = 0; $i < 2000; $i++) {
        $s += $a[$i];
        $a[$i] = $s % 1000;
    }
    return $s + $a[1999];
}
return run();
