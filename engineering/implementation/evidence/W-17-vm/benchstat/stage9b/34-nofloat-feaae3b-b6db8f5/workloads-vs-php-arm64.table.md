| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.21 |
| float | 2000 | 50.9 | 13.7 | 3.7x | 10/10 | 1.6 | 31.4x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 792.3 | 107.0 | 7.4x | 10/10 | 65.5 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 211.9 | 25.7 | 8.3x | 10/10 | 7.1 | 29.6x | 5.13 | no | | |
| array_assoc | 2000 | 343.7 | 51.7 | 6.7x | 10/10 | 16.8 | 20.5x | 10.33 | no | | |
| array_foreach | 2000 | 197.1 | 21.0 | 9.4x | 10/10 | 7.6 | 25.9x | 4.21 | no | | |
| call | 2000 | 203.4 | 17.8 | 11.4x | 10/10 | 5.9 | 34.6x | 3.56 | no | 1.96 | |
| recursion | 5167 | 165.8 | 15.9 | 10.5x | 10/10 | 7.4 | 22.4x | 3.17 | no | 1.18 | 7.22 |
| method | 2000 | 526.4 | 39.3 | 13.4x | 10/10 | 10.0 | 52.8x | 7.86 | no | | |
| closure | 2000 | 391.9 | 28.5 | 13.7x | 10/10 | 12.5 | 31.2x | 5.71 | no | | |
| generator | 2000 | 335.8 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4054 ns, PHP 11 ns.
