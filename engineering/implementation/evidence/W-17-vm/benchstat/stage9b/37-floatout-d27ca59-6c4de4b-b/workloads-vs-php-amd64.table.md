| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.0 | 11.7 | 3.3x | 10/10 | 6.3 | 6.2x | 2.34 | no | 3.47 | 14.28 |
| float | 2000 | 40.3 | 10.2 | 3.9x | 10/10 | 1.0 | 38.6x | 2.05 | no | 1.04 | 7.22 |
| concat | 2000 | 496.3 | 68.3 | 7.3x | 10/10 | 47.0 | 10.6x | 13.67 | no | | |
| array_rw | 2000 | 149.3 | 16.7 | 8.9x | 10/10 | 5.8 | 25.8x | 3.34 | no | | |
| array_assoc | 2000 | 244.3 | 28.8 | 8.5x | 10/10 | 8.3 | 29.6x | 5.77 | no | | |
| array_foreach | 2000 | 136.2 | 13.1 | 10.4x | 10/10 | 4.0 | 33.7x | 2.63 | no | | |
| call | 2000 | 121.0 | 11.4 | 10.6x | 10/10 | 3.4 | 35.6x | 2.29 | no | 1.40 | |
| recursion | 5167 | 103.4 | 9.9 | 10.5x | 10/10 | 3.3 | 31.5x | 1.98 | no | 1.19 | 5.93 |
| method | 2000 | 328.9 | 24.4 | 13.5x | 10/10 | 5.3 | 62.1x | 4.88 | no | | |
| closure | 2000 | 239.4 | 19.0 | 12.6x | 10/10 | 7.0 | 34.4x | 3.79 | no | | |
| generator | 2000 | 196.8 | 23.7 | 8.3x | 10/10 | 18.2 | 10.8x | 4.73 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2332 ns, PHP 6 ns.
