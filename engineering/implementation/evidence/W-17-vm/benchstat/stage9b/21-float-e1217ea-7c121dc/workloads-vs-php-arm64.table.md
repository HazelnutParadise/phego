| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.0 | 16.6 | 2.6x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 15.12 |
| float | 2000 | 42.3 | 13.7 | 3.1x | 10/10 | 1.6 | 26.1x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 795.3 | 107.0 | 7.4x | 10/10 | 65.5 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 213.1 | 25.7 | 8.3x | 10/10 | 7.1 | 29.8x | 5.15 | no | | |
| array_assoc | 2000 | 329.0 | 51.7 | 6.4x | 10/10 | 16.7 | 19.7x | 10.34 | no | | |
| array_foreach | 2000 | 191.5 | 21.0 | 9.1x | 10/10 | 7.6 | 25.2x | 4.21 | no | | |
| call | 2000 | 202.4 | 17.8 | 11.4x | 10/10 | 5.9 | 34.3x | 3.56 | no | 1.96 | |
| recursion | 5167 | 166.1 | 15.9 | 10.4x | 10/10 | 7.4 | 22.5x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 527.8 | 39.4 | 13.4x | 10/10 | 10.0 | 52.9x | 7.89 | no | | |
| closure | 2000 | 391.3 | 28.5 | 13.7x | 10/10 | 12.5 | 31.4x | 5.71 | no | | |
| generator | 2000 | 335.7 | 36.5 | 9.2x | 10/10 | 30.5 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4198 ns, PHP 11 ns.
