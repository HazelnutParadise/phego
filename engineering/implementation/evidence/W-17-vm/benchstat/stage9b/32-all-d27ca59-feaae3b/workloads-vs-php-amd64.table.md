| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.9 | 11.6 | 3.4x | 10/10 | 5.9 | 6.8x | 2.33 | no | 3.45 | 14.21 |
| float | 2000 | 45.2 | 10.2 | 4.4x | 10/10 | 1.0 | 43.5x | 2.04 | no | 1.04 | 6.96 |
| concat | 2000 | 484.9 | 67.9 | 7.1x | 10/10 | 46.6 | 10.4x | 13.59 | no | | |
| array_rw | 2000 | 151.8 | 16.4 | 9.3x | 10/10 | 5.7 | 26.4x | 3.28 | no | | |
| array_assoc | 2000 | 243.8 | 28.6 | 8.5x | 10/10 | 8.1 | 29.9x | 5.72 | no | | |
| array_foreach | 2000 | 137.6 | 13.0 | 10.6x | 10/10 | 4.0 | 34.4x | 2.60 | no | | |
| call | 2000 | 120.6 | 11.3 | 10.6x | 10/10 | 3.4 | 35.6x | 2.27 | no | 1.40 | |
| recursion | 5167 | 103.6 | 9.9 | 10.5x | 10/10 | 3.3 | 31.6x | 1.97 | no | 1.15 | 5.90 |
| method | 2000 | 331.5 | 24.4 | 13.6x | 10/10 | 5.3 | 62.8x | 4.88 | no | | |
| closure | 2000 | 237.6 | 18.9 | 12.6x | 10/10 | 6.9 | 34.5x | 3.78 | no | | |
| generator | 2000 | 199.5 | 23.5 | 8.5x | 10/10 | 18.1 | 11.0x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2328 ns, PHP 6 ns.
