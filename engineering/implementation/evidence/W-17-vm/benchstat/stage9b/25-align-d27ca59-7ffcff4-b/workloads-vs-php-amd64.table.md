| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.3 | 11.7 | 3.4x | 10/10 | 6.3 | 6.2x | 2.34 | no | 3.47 | 14.27 |
| float | 2000 | 45.4 | 10.2 | 4.5x | 10/10 | 1.0 | 43.5x | 2.04 | no | 1.04 | 7.28 |
| concat | 2000 | 488.5 | 68.4 | 7.1x | 10/10 | 46.9 | 10.4x | 13.68 | no | | |
| array_rw | 2000 | 153.3 | 16.5 | 9.3x | 10/10 | 5.8 | 26.5x | 3.31 | no | | |
| array_assoc | 2000 | 245.0 | 29.1 | 8.4x | 10/10 | 8.3 | 29.7x | 5.82 | no | | |
| array_foreach | 2000 | 138.8 | 13.2 | 10.5x | 10/10 | 4.1 | 34.0x | 2.64 | no | | |
| call | 2000 | 125.8 | 11.4 | 11.0x | 10/10 | 3.4 | 37.0x | 2.28 | no | 1.44 | |
| recursion | 5167 | 102.9 | 9.9 | 10.4x | 10/10 | 3.3 | 31.2x | 1.98 | no | 1.20 | 5.97 |
| method | 2000 | 340.6 | 24.5 | 13.9x | 10/10 | 5.3 | 64.3x | 4.89 | no | | |
| closure | 2000 | 240.5 | 19.0 | 12.7x | 10/10 | 6.9 | 34.7x | 3.80 | no | | |
| generator | 2000 | 194.6 | 23.7 | 8.2x | 10/10 | 18.2 | 10.7x | 4.73 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2323 ns, PHP 6 ns.
