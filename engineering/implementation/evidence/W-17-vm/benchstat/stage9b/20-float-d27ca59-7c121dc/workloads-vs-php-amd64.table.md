| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 40.2 | 11.7 | 3.5x | 10/10 | 5.9 | 6.9x | 2.33 | no | 3.46 | 14.21 |
| float | 2000 | 42.6 | 10.2 | 4.2x | 10/10 | 1.0 | 41.0x | 2.03 | no | 1.04 | 7.26 |
| concat | 2000 | 485.6 | 68.1 | 7.1x | 10/10 | 46.7 | 10.4x | 13.61 | no | | |
| array_rw | 2000 | 149.0 | 16.5 | 9.0x | 10/10 | 5.8 | 25.8x | 3.31 | no | | |
| array_assoc | 2000 | 236.0 | 28.9 | 8.2x | 10/10 | 8.2 | 28.7x | 5.78 | no | | |
| array_foreach | 2000 | 133.1 | 13.1 | 10.2x | 10/10 | 4.0 | 33.1x | 2.62 | no | | |
| call | 2000 | 121.3 | 11.4 | 10.7x | 10/10 | 3.4 | 35.6x | 2.27 | no | 1.44 | |
| recursion | 5167 | 103.2 | 9.9 | 10.4x | 10/10 | 3.3 | 31.5x | 1.98 | no | 1.20 | 5.96 |
| method | 2000 | 331.5 | 24.5 | 13.5x | 10/10 | 5.3 | 62.7x | 4.90 | no | | |
| closure | 2000 | 238.2 | 19.0 | 12.5x | 10/10 | 6.9 | 34.4x | 3.80 | no | | |
| generator | 2000 | 193.5 | 23.6 | 8.2x | 10/10 | 18.1 | 10.7x | 4.72 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2361 ns, PHP 6 ns.
