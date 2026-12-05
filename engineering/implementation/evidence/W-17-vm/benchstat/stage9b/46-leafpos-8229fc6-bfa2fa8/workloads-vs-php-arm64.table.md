| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.18 |
| float | 2000 | 42.3 | 13.7 | 3.1x | 10/10 | 1.6 | 26.1x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 795.2 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 213.2 | 26.0 | 8.2x | 10/10 | 7.1 | 29.8x | 5.20 | no | | |
| array_assoc | 2000 | 345.9 | 51.8 | 6.7x | 10/10 | 16.8 | 20.6x | 10.36 | no | | |
| array_foreach | 2000 | 196.9 | 21.0 | 9.4x | 10/10 | 7.5 | 26.3x | 4.21 | no | | |
| call | 2000 | 66.2 | 17.8 | 3.7x | 10/10 | 5.9 | 11.2x | 3.56 | no | 1.96 | |
| recursion | 5167 | 165.4 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.24 |
| method | 2000 | 525.1 | 39.4 | 13.3x | 10/10 | 10.0 | 52.6x | 7.87 | no | | |
| closure | 2000 | 393.4 | 28.5 | 13.8x | 10/10 | 12.5 | 31.5x | 5.69 | no | | |
| generator | 2000 | 336.5 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.32 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4104 ns, PHP 11 ns.
