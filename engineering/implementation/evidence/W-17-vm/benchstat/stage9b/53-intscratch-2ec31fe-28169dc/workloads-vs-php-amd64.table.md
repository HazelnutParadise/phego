| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.8 | 11.6 | 3.3x | 10/10 | 6.3 | 6.2x | 2.32 | no | 3.45 | 14.29 |
| float | 2000 | 41.8 | 10.2 | 4.1x | 10/10 | 1.0 | 40.2x | 2.04 | no | 1.03 | 7.26 |
| concat | 2000 | 490.3 | 67.9 | 7.2x | 10/10 | 46.7 | 10.5x | 13.58 | no | | |
| array_rw | 2000 | 148.7 | 16.7 | 8.9x | 10/10 | 5.8 | 25.8x | 3.34 | no | | |
| array_assoc | 2000 | 244.3 | 29.1 | 8.4x | 10/10 | 8.2 | 29.8x | 5.82 | no | | |
| array_foreach | 2000 | 136.6 | 13.0 | 10.5x | 10/10 | 4.1 | 33.7x | 2.60 | no | | |
| call | 2000 | 46.6 | 11.4 | 4.1x | 10/10 | 3.4 | 13.7x | 2.27 | no | 1.43 | |
| recursion | 5167 | 29.3 | 9.9 | 3.0x | 10/10 | 3.3 | 8.9x | 1.97 | no | 1.18 | 5.94 |
| method | 2000 | 339.0 | 24.5 | 13.9x | 10/10 | 5.3 | 64.1x | 4.89 | no | | |
| closure | 2000 | 246.1 | 18.9 | 13.0x | 10/10 | 6.9 | 35.5x | 3.78 | no | | |
| generator | 2000 | 191.1 | 23.6 | 8.1x | 10/10 | 18.1 | 10.5x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2318 ns, PHP 6 ns.
