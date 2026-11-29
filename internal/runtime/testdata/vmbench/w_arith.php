<?php
// Integer arithmetic, comparison and branches in a for loop: 2,000 rounds.
function run() {
    $s = 0;
    for ($i = 0; $i < 2000; $i++) {
        $s = ($s + $i * 3) % 1000003;
        if ($i % 3 == 0) { $s += 2; } else { $s -= 1; }
    }
    return $s;
}
return run();
