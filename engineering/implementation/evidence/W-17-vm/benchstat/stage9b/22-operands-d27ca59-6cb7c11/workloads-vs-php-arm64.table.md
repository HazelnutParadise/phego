| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.6 | 13.7 | 2.6x | 10/10 | 4.7 | 7.5x | 2.74 | no | 3.78 | 9.29 |
| float | 2000 | 39.0 | 12.1 | 3.2x | 10/10 | 1.7 | 22.8x | 2.42 | no | 2.05 | 5.17 |
| concat | 2000 | 596.5 | 69.2 | 8.6x | 10/10 | 48.1 | 12.4x | 13.83 | no | | |
| array_rw | 2000 | 159.3 | 23.6 | 6.8x | 10/10 | 6.5 | 24.6x | 4.71 | no | | |
| array_assoc | 2000 | 237.6 | 38.9 | 6.1x | 10/10 | 15.1 | 15.7x | 7.78 | no | | |
| array_foreach | 2000 | 148.2 | 17.5 | 8.5x | 10/10 | 7.7 | 19.2x | 3.50 | no | | |
| call | 2000 | 138.8 | 15.3 | 9.1x | 10/10 | 6.2 | 22.5x | 3.06 | no | 1.89 | |
| recursion | 5167 | 114.7 | 13.4 | 8.5x | 10/10 | 5.0 | 23.0x | 2.69 | no | 1.16 | 4.94 |
| method | 2000 | 384.2 | 32.3 | 11.9x | 10/10 | 7.3 | 52.5x | 6.45 | no | | |
| closure | 2000 | 293.0 | 23.3 | 12.6x | 10/10 | 12.4 | 23.6x | 4.66 | no | | |
| generator | 2000 | 237.4 | 31.4 | 7.6x | 10/10 | 25.0 | 9.5x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3240 ns, PHP 10 ns.
