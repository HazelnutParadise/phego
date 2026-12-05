| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.9 | 13.7 | 2.6x | 10/10 | 4.7 | 7.6x | 2.74 | no | 3.78 | 9.29 |
| float | 2000 | 39.0 | 12.1 | 3.2x | 10/10 | 1.7 | 22.8x | 2.42 | no | 2.05 | 5.18 |
| concat | 2000 | 597.6 | 69.2 | 8.6x | 10/10 | 48.1 | 12.4x | 13.84 | no | | |
| array_rw | 2000 | 160.6 | 23.6 | 6.8x | 10/10 | 6.7 | 24.1x | 4.73 | no | | |
| array_assoc | 2000 | 244.9 | 39.0 | 6.3x | 10/10 | 15.1 | 16.3x | 7.80 | no | | |
| array_foreach | 2000 | 152.0 | 17.5 | 8.7x | 10/10 | 7.8 | 19.5x | 3.50 | no | | |
| call | 2000 | 139.0 | 15.3 | 9.1x | 10/10 | 6.2 | 22.5x | 3.07 | no | 1.89 | |
| recursion | 5167 | 115.8 | 13.4 | 8.6x | 10/10 | 5.0 | 23.2x | 2.69 | no | 1.16 | 4.94 |
| method | 2000 | 388.4 | 32.3 | 12.0x | 10/10 | 7.3 | 53.1x | 6.46 | no | | |
| closure | 2000 | 294.7 | 23.2 | 12.7x | 10/10 | 12.4 | 23.7x | 4.65 | no | | |
| generator | 2000 | 238.4 | 31.4 | 7.6x | 10/10 | 25.0 | 9.5x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3158 ns, PHP 10 ns.
