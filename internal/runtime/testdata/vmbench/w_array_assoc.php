<?php
// String-keyed array writes and reads: 2,000 rounds over eight keys.
function run() {
    $keys = ['alpha', 'beta', 'gamma', 'delta', 'epsilon', 'zeta', 'eta', 'theta'];
    $m = [];
    foreach ($keys as $k) { $m[$k] = 0; }
    $s = 0;
    for ($i = 0; $i < 2000; $i++) {
        $k = $keys[$i % 8];
        $m[$k] = $m[$k] + $i;
        $s += $m[$keys[($i + 3) % 8]];
    }
    return $s % 1000003;
}
return run();
