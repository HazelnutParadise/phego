| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.2 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 15.22 |
| float | 2000 | 49.1 | 13.7 | 3.6x | 10/10 | 1.6 | 30.3x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 791.8 | 107.1 | 7.4x | 10/10 | 65.6 | 12.1x | 21.42 | no | | |
| array_rw | 2000 | 216.3 | 25.7 | 8.4x | 10/10 | 7.2 | 30.2x | 5.15 | no | | |
| array_assoc | 2000 | 329.4 | 51.7 | 6.4x | 10/10 | 16.8 | 19.6x | 10.33 | no | | |
| array_foreach | 2000 | 194.6 | 21.1 | 9.2x | 10/10 | 7.6 | 25.7x | 4.21 | no | | |
| call | 2000 | 202.3 | 17.8 | 11.3x | 10/10 | 5.9 | 34.3x | 3.57 | no | 1.96 | |
| recursion | 5167 | 166.5 | 15.9 | 10.5x | 10/10 | 7.4 | 22.5x | 3.18 | no | 1.18 | 7.21 |
| method | 2000 | 527.0 | 39.3 | 13.4x | 10/10 | 10.0 | 52.8x | 7.87 | no | | |
| closure | 2000 | 391.7 | 28.6 | 13.7x | 10/10 | 12.5 | 31.3x | 5.71 | no | | |
| generator | 2000 | 336.7 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4124 ns, PHP 11 ns.
