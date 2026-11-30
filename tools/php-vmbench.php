<?php
// Times one program of internal/runtime/testdata/vmbench with PHP, as
// BenchmarkVMGenerators times it with Phego, and prints one line in Go's
// benchmark format so benchstat can put the two side by side.
//
// Usage: php -n tools/php-vmbench.php FILE NAME ELEMENTS PROCS [FAMILY WANT]
//   FILE      the program; it defines run() and ends with "return run();"
//   NAME      the sub-benchmark name (foreach, yieldfrom, send, array, empty)
//   ELEMENTS  the number of elements the program walks, for ns/elem
//   PROCS     the -N suffix Go adds to the name (GOMAXPROCS)
//   FAMILY    the Go benchmark the line is printed as, without "Benchmark"
//             (default VMGenerators)
//   WANT      the integer run() must return (default: the sum of
//             0..ELEMENTS-1, which every VMGenerators program returns)
//
// The program runs once through include (which also checks its return
// value), then run() is called until at least one second has passed. Each
// call is one op, like one Run in the Go benchmark; PHP compiles the file
// once, as Phego compiles it once before timing.
[, $file, $name, $elements, $procs] = $argv;
$family = $argv[5] ?? 'VMGenerators';
$elements = (int)$elements;
$want = isset($argv[6]) ? (int)$argv[6] : ($elements > 1 ? intdiv($elements * ($elements - 1), 2) : 0);
$got = include $file;
if ($got !== $want) {
    fwrite(STDERR, "$file returned " . var_export($got, true) . ", want $want\n");
    exit(1);
}
$n = 1;
for (;;) {
    $t = hrtime(true);
    for ($i = 0; $i < $n; $i++) {
        run();
    }
    $d = hrtime(true) - $t;
    if ($d >= 1e9) {
        break;
    }
    $n = max($n * 2, (int)($n * 1.2e9 / max($d, 1)));
}
printf("Benchmark%s/%s-%d\t%d\t%.1f ns/op\t%.2f ns/elem\n", $family, $name, (int)$procs, $n, $d / $n, $d / $n / $elements);
