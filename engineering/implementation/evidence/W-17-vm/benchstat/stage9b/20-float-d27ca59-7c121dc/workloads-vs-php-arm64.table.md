| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.29 |
| float | 2000 | 42.1 | 13.7 | 3.1x | 10/10 | 1.6 | 26.0x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 795.2 | 107.0 | 7.4x | 10/10 | 65.5 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 210.6 | 25.8 | 8.2x | 10/10 | 7.1 | 29.5x | 5.16 | no | | |
| array_assoc | 2000 | 328.7 | 51.6 | 6.4x | 10/10 | 16.8 | 19.6x | 10.32 | no | | |
| array_foreach | 2000 | 188.8 | 21.0 | 9.0x | 10/10 | 7.7 | 24.4x | 4.21 | no | | |
| call | 2000 | 202.2 | 17.8 | 11.3x | 10/10 | 5.9 | 34.2x | 3.57 | no | 1.96 | |
| recursion | 5167 | 166.0 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 527.5 | 39.4 | 13.4x | 10/10 | 10.0 | 52.9x | 7.88 | no | | |
| closure | 2000 | 391.0 | 28.6 | 13.7x | 10/10 | 12.5 | 31.3x | 5.71 | no | | |
| generator | 2000 | 336.2 | 36.6 | 9.2x | 10/10 | 30.5 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4113 ns, PHP 11 ns.
