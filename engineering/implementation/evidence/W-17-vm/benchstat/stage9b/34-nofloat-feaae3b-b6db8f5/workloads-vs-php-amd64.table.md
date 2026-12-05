| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.9 | 12.1 | 3.2x | 10/10 | 3.6 | 10.9x | 2.42 | no | 3.44 | 11.06 |
| float | 2000 | 36.5 | 9.5 | 3.8x | 10/10 | 1.3 | 28.1x | 1.90 | no | 1.24 | 5.98 |
| concat | 2000 | 444.0 | 58.4 | 7.6x | 10/10 | 39.1 | 11.4x | 11.67 | no | | |
| array_rw | 2000 | 126.4 | 13.8 | 9.1x | 10/10 | 4.2 | 30.3x | 2.76 | no | | |
| array_assoc | 2000 | 253.2 | 26.3 | 9.6x | 10/10 | 8.5 | 29.7x | 5.26 | no | | |
| array_foreach | 2000 | 115.6 | 11.2 | 10.3x | 10/10 | 3.7 | 31.4x | 2.24 | no | | |
| call | 2000 | 105.6 | 8.6 | 12.3x | 10/10 | 2.4 | 44.4x | 1.72 | no | 1.44 | |
| recursion | 5167 | 94.6 | 8.1 | 11.6x | 10/10 | 3.9 | 24.1x | 1.62 | no | 1.15 | 4.74 |
| method | 2000 | 290.7 | 22.6 | 12.8x | 10/10 | 4.9 | 59.5x | 4.53 | no | | |
| closure | 2000 | 227.7 | 15.3 | 14.9x | 10/10 | 6.4 | 35.6x | 3.06 | no | | |
| generator | 2000 | 166.8 | 19.0 | 8.8x | 10/10 | 15.5 | 10.7x | 3.81 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2314 ns, PHP 5 ns.
