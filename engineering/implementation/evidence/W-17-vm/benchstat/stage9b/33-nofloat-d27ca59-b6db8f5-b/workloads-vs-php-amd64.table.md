| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.6 | 11.6 | 3.2x | 10/10 | 5.9 | 6.4x | 2.33 | no | 3.45 | 14.23 |
| float | 2000 | 47.7 | 10.2 | 4.7x | 10/10 | 1.0 | 45.8x | 2.04 | no | 1.03 | 7.21 |
| concat | 2000 | 495.7 | 68.2 | 7.3x | 10/10 | 46.8 | 10.6x | 13.64 | no | | |
| array_rw | 2000 | 148.0 | 16.6 | 8.9x | 10/10 | 5.8 | 25.6x | 3.32 | no | | |
| array_assoc | 2000 | 243.4 | 28.9 | 8.4x | 10/10 | 8.2 | 29.7x | 5.79 | no | | |
| array_foreach | 2000 | 135.8 | 13.2 | 10.3x | 10/10 | 4.0 | 33.6x | 2.63 | no | | |
| call | 2000 | 120.8 | 11.4 | 10.6x | 10/10 | 3.4 | 35.6x | 2.28 | no | 1.40 | |
| recursion | 5167 | 103.3 | 9.9 | 10.4x | 10/10 | 3.3 | 31.4x | 1.98 | no | 1.19 | 5.90 |
| method | 2000 | 328.4 | 24.4 | 13.4x | 10/10 | 5.3 | 62.1x | 4.89 | no | | |
| closure | 2000 | 239.2 | 18.9 | 12.6x | 10/10 | 6.9 | 34.5x | 3.79 | no | | |
| generator | 2000 | 196.6 | 23.6 | 8.3x | 10/10 | 18.2 | 10.8x | 4.72 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2340 ns, PHP 6 ns.
