| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.1 | 11.6 | 3.3x | 10/10 | 5.8 | 6.6x | 2.31 | no | 3.44 | 14.14 |
| float | 2000 | 40.6 | 10.1 | 4.0x | 10/10 | 1.0 | 39.2x | 2.02 | no | 1.03 | 7.16 |
| concat | 2000 | 483.2 | 67.9 | 7.1x | 10/10 | 46.5 | 10.4x | 13.58 | no | | |
| array_rw | 2000 | 150.6 | 16.4 | 9.2x | 10/10 | 5.7 | 26.4x | 3.29 | no | | |
| array_assoc | 2000 | 242.9 | 28.5 | 8.5x | 10/10 | 8.2 | 29.8x | 5.70 | no | | |
| array_foreach | 2000 | 134.8 | 13.0 | 10.4x | 10/10 | 4.0 | 33.8x | 2.60 | no | | |
| call | 2000 | 47.5 | 11.2 | 4.2x | 10/10 | 3.4 | 14.1x | 2.25 | no | 1.39 | |
| recursion | 5167 | 101.2 | 9.8 | 10.3x | 10/10 | 3.3 | 31.1x | 1.96 | no | 1.18 | 5.87 |
| method | 2000 | 326.8 | 24.3 | 13.4x | 10/10 | 5.2 | 62.3x | 4.86 | no | | |
| closure | 2000 | 235.2 | 18.8 | 12.5x | 10/10 | 6.9 | 34.3x | 3.77 | no | | |
| generator | 2000 | 193.5 | 23.4 | 8.3x | 10/10 | 18.0 | 10.8x | 4.68 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2262 ns, PHP 6 ns.
