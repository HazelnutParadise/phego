| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.24 |
| float | 2000 | 41.6 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 793.1 | 106.9 | 7.4x | 10/10 | 65.6 | 12.1x | 21.39 | no | | |
| array_rw | 2000 | 213.1 | 26.0 | 8.2x | 10/10 | 7.1 | 29.8x | 5.19 | no | | |
| array_assoc | 2000 | 344.4 | 51.7 | 6.7x | 10/10 | 16.8 | 20.5x | 10.34 | no | | |
| array_foreach | 2000 | 197.8 | 21.0 | 9.4x | 10/10 | 7.6 | 26.1x | 4.21 | no | | |
| call | 2000 | 66.5 | 17.8 | 3.7x | 10/10 | 5.9 | 11.3x | 3.56 | no | 1.96 | |
| recursion | 5167 | 165.7 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 525.1 | 39.4 | 13.3x | 10/10 | 10.0 | 52.6x | 7.87 | no | | |
| closure | 2000 | 393.6 | 28.3 | 13.9x | 10/10 | 12.5 | 31.4x | 5.66 | no | | |
| generator | 2000 | 335.4 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4078 ns, PHP 11 ns.
