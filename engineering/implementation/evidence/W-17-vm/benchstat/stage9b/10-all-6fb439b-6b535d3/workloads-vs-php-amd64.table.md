| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.8 | 11.6 | 3.1x | 10/10 | 6.1 | 5.9x | 2.33 | no | 3.46 | 14.22 |
| float | 2000 | 41.6 | 10.2 | 4.1x | 10/10 | 1.0 | 40.1x | 2.04 | no | 1.04 | 7.20 |
| concat | 2000 | 922.2 | 68.2 | 13.5x | 10/10 | 46.7 | 19.8x | 13.64 | no | | |
| array_rw | 2000 | 177.8 | 16.6 | 10.7x | 10/10 | 5.8 | 30.9x | 3.31 | no | | |
| array_assoc | 2000 | 401.3 | 28.7 | 14.0x | 10/10 | 8.2 | 49.0x | 5.73 | no | | |
| array_foreach | 2000 | 150.6 | 13.1 | 11.5x | 10/10 | 4.0 | 37.5x | 2.61 | no | | |
| call | 2000 | 152.8 | 11.4 | 13.5x | 10/10 | 3.4 | 45.1x | 2.27 | no | 1.40 | |
| recursion | 5167 | 131.2 | 9.9 | 13.3x | 10/10 | 3.3 | 40.0x | 1.98 | no | 1.15 | 5.90 |
| method | 2000 | 445.8 | 24.5 | 18.2x | 10/10 | 5.3 | 84.5x | 4.89 | no | | |
| closure | 2000 | 264.8 | 18.9 | 14.0x | 10/10 | 6.9 | 38.4x | 3.79 | no | | |
| generator | 2000 | 194.7 | 23.6 | 8.3x | 10/10 | 18.1 | 10.7x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2364 ns, PHP 6 ns.
