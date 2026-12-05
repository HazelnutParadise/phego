| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.2 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.02 |
| float | 2000 | 48.1 | 13.7 | 3.5x | 10/10 | 1.6 | 29.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 789.5 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.40 | no | | |
| array_rw | 2000 | 215.0 | 25.8 | 8.3x | 10/10 | 7.2 | 30.1x | 5.17 | no | | |
| array_assoc | 2000 | 343.9 | 51.7 | 6.7x | 10/10 | 16.8 | 20.5x | 10.33 | no | | |
| array_foreach | 2000 | 198.7 | 21.0 | 9.4x | 10/10 | 7.6 | 26.1x | 4.21 | no | | |
| call | 2000 | 202.6 | 17.8 | 11.4x | 10/10 | 5.9 | 34.4x | 3.57 | no | 1.97 | |
| recursion | 5167 | 165.8 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 525.8 | 39.4 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 393.8 | 28.4 | 13.8x | 10/10 | 12.5 | 31.5x | 5.69 | no | | |
| generator | 2000 | 332.4 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4238 ns, PHP 11 ns.
