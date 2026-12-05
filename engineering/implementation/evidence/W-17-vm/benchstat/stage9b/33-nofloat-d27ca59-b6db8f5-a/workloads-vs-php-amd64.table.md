| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.4 | 11.6 | 3.2x | 10/10 | 6.3 | 6.0x | 2.32 | no | 3.44 | 14.14 |
| float | 2000 | 47.3 | 10.1 | 4.7x | 10/10 | 1.0 | 45.7x | 2.02 | no | 1.03 | 7.18 |
| concat | 2000 | 490.6 | 67.9 | 7.2x | 10/10 | 46.6 | 10.5x | 13.58 | no | | |
| array_rw | 2000 | 147.6 | 16.4 | 9.0x | 10/10 | 5.7 | 25.8x | 3.28 | no | | |
| array_assoc | 2000 | 241.6 | 28.6 | 8.5x | 10/10 | 8.1 | 29.7x | 5.71 | no | | |
| array_foreach | 2000 | 134.3 | 13.0 | 10.3x | 10/10 | 4.0 | 33.6x | 2.60 | no | | |
| call | 2000 | 119.7 | 11.3 | 10.6x | 10/10 | 3.4 | 35.5x | 2.26 | no | 1.39 | |
| recursion | 5167 | 102.2 | 9.8 | 10.4x | 10/10 | 3.3 | 31.2x | 1.97 | no | 1.18 | 5.88 |
| method | 2000 | 326.1 | 24.3 | 13.4x | 10/10 | 5.3 | 62.1x | 4.86 | no | | |
| closure | 2000 | 238.0 | 18.8 | 12.6x | 10/10 | 6.9 | 34.6x | 3.77 | no | | |
| generator | 2000 | 195.1 | 23.5 | 8.3x | 10/10 | 18.0 | 10.9x | 4.69 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2269 ns, PHP 6 ns.
