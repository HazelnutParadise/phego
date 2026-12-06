| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.31 | no | 3.75 | 15.20 |
| float | 2000 | 41.7 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 789.5 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.39 | no | | |
| array_rw | 2000 | 214.0 | 25.7 | 8.3x | 10/10 | 7.1 | 29.9x | 5.13 | no | | |
| array_assoc | 2000 | 348.1 | 51.8 | 6.7x | 10/10 | 16.8 | 20.7x | 10.35 | no | | |
| array_foreach | 2000 | 196.8 | 21.1 | 9.3x | 10/10 | 7.7 | 25.4x | 4.21 | no | | |
| call | 2000 | 66.3 | 17.9 | 3.7x | 10/10 | 5.9 | 11.2x | 3.57 | no | 1.96 | |
| recursion | 5167 | 36.4 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 168.9 | 39.4 | 4.3x | 10/10 | 10.0 | 16.9x | 7.89 | no | | |
| closure | 2000 | 85.2 | 28.6 | 3.0x | 10/10 | 12.5 | 6.8x | 5.72 | no | | |
| generator | 2000 | 338.0 | 36.5 | 9.3x | 10/10 | 30.6 | 11.1x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4000 ns, PHP 11 ns.
