| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.0 | 11.7 | 3.3x | 10/10 | 5.8 | 6.7x | 2.33 | no | 3.47 | 14.25 |
| float | 2000 | 41.6 | 10.2 | 4.1x | 10/10 | 1.0 | 39.9x | 2.04 | no | 1.04 | 7.29 |
| concat | 2000 | 484.3 | 68.3 | 7.1x | 10/10 | 46.8 | 10.4x | 13.66 | no | | |
| array_rw | 2000 | 150.0 | 16.6 | 9.0x | 10/10 | 5.8 | 25.9x | 3.32 | no | | |
| array_assoc | 2000 | 244.7 | 28.8 | 8.5x | 10/10 | 8.2 | 29.8x | 5.76 | no | | |
| array_foreach | 2000 | 138.9 | 13.2 | 10.5x | 10/10 | 4.0 | 34.5x | 2.64 | no | | |
| call | 2000 | 46.5 | 11.4 | 4.1x | 10/10 | 3.4 | 13.7x | 2.27 | no | 1.44 | |
| recursion | 5167 | 29.4 | 9.9 | 3.0x | 10/10 | 3.3 | 9.0x | 1.98 | no | 1.19 | 5.97 |
| method | 2000 | 336.3 | 24.5 | 13.7x | 10/10 | 5.3 | 63.5x | 4.90 | no | | |
| closure | 2000 | 237.7 | 19.0 | 12.5x | 10/10 | 7.0 | 34.1x | 3.80 | no | | |
| generator | 2000 | 194.6 | 23.6 | 8.3x | 10/10 | 18.2 | 10.7x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2334 ns, PHP 6 ns.
