<?php
// Float arithmetic and comparison in a for loop: 2,000 rounds. No
// quickened sequence applies to floats, so this is what giving up costs.
function run() {
    $s = 0.5;
    for ($i = 0; $i < 2000; $i++) {
        $x = $i * 0.25;
        $s = $s + $x;
        if ($x < $s) { $s = $s - 0.125; }
    }
    return (int)$s;
}
return run();
