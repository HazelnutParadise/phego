| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.2 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.11 |
| float | 2000 | 48.2 | 13.7 | 3.5x | 10/10 | 1.6 | 29.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 789.8 | 107.1 | 7.4x | 10/10 | 65.6 | 12.0x | 21.41 | no | | |
| array_rw | 2000 | 216.6 | 25.7 | 8.4x | 10/10 | 7.2 | 30.3x | 5.13 | no | | |
| array_assoc | 2000 | 343.8 | 51.8 | 6.6x | 10/10 | 16.7 | 20.5x | 10.35 | no | | |
| array_foreach | 2000 | 199.7 | 21.1 | 9.5x | 10/10 | 7.5 | 26.5x | 4.21 | no | | |
| call | 2000 | 202.7 | 17.8 | 11.4x | 10/10 | 5.9 | 34.4x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.9 | 15.9 | 10.4x | 10/10 | 7.4 | 22.5x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 526.4 | 39.4 | 13.4x | 10/10 | 10.0 | 52.8x | 7.88 | no | | |
| closure | 2000 | 393.8 | 28.4 | 13.9x | 10/10 | 12.5 | 31.5x | 5.68 | no | | |
| generator | 2000 | 332.4 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4192 ns, PHP 11 ns.
