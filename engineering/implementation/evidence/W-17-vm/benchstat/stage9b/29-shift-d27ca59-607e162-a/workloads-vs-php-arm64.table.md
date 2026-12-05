| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.19 |
| float | 2000 | 47.9 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 797.6 | 107.0 | 7.5x | 10/10 | 65.5 | 12.2x | 21.39 | no | | |
| array_rw | 2000 | 277.8 | 26.0 | 10.7x | 10/10 | 7.2 | 38.8x | 5.19 | no | | |
| array_assoc | 2000 | 690.6 | 51.7 | 13.3x | 10/10 | 16.7 | 41.2x | 10.35 | no | | |
| array_foreach | 2000 | 229.9 | 21.0 | 10.9x | 10/10 | 7.5 | 30.5x | 4.21 | no | | |
| call | 2000 | 203.6 | 17.8 | 11.4x | 10/10 | 5.9 | 34.5x | 3.56 | no | 1.96 | |
| recursion | 5167 | 167.3 | 15.9 | 10.5x | 10/10 | 7.4 | 22.6x | 3.17 | no | 1.18 | 7.23 |
| method | 2000 | 528.8 | 39.5 | 13.4x | 10/10 | 10.0 | 53.0x | 7.89 | no | | |
| closure | 2000 | 395.6 | 28.5 | 13.9x | 10/10 | 12.5 | 31.6x | 5.71 | no | | |
| generator | 2000 | 332.5 | 36.5 | 9.1x | 10/10 | 30.5 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4132 ns, PHP 11 ns.
