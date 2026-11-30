| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.0 | 11.6 | 3.0x | 10/10 | 6.1 | 5.7x | 2.32 | no | 3.44 | 14.16 |
| float | 2000 | 41.1 | 10.1 | 4.1x | 10/10 | 1.0 | 39.7x | 2.02 | no | 1.03 | 7.23 |
| concat | 2000 | 898.8 | 67.8 | 13.3x | 10/10 | 46.4 | 19.4x | 13.56 | no | | |
| array_rw | 2000 | 171.8 | 16.4 | 10.5x | 10/10 | 5.7 | 29.9x | 3.28 | no | | |
| array_assoc | 2000 | 383.2 | 28.5 | 13.5x | 10/10 | 8.1 | 47.1x | 5.70 | no | | |
| array_foreach | 2000 | 152.0 | 13.0 | 11.6x | 10/10 | 4.0 | 38.1x | 2.61 | no | | |
| call | 2000 | 148.0 | 11.3 | 13.1x | 10/10 | 3.4 | 43.8x | 2.26 | no | 1.43 | |
| recursion | 5167 | 134.7 | 9.8 | 13.7x | 10/10 | 3.3 | 41.2x | 1.96 | no | 1.18 | 5.92 |
| method | 2000 | 427.1 | 24.3 | 17.6x | 10/10 | 5.2 | 81.6x | 4.86 | no | | |
| closure | 2000 | 255.8 | 18.8 | 13.6x | 10/10 | 6.8 | 37.4x | 3.76 | no | | |
| generator | 2000 | 199.2 | 23.5 | 8.5x | 10/10 | 18.0 | 11.1x | 4.69 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2285 ns, PHP 6 ns.
