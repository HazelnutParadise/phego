| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.8 | 13.7 | 2.6x | 10/10 | 4.7 | 7.6x | 2.74 | no | 3.78 | 9.29 |
| float | 2000 | 39.1 | 12.1 | 3.2x | 10/10 | 1.7 | 22.8x | 2.42 | no | 2.05 | 5.18 |
| concat | 2000 | 596.4 | 69.2 | 8.6x | 10/10 | 48.1 | 12.4x | 13.84 | no | | |
| array_rw | 2000 | 161.6 | 23.7 | 6.8x | 10/10 | 6.6 | 24.3x | 4.73 | no | | |
| array_assoc | 2000 | 244.9 | 39.0 | 6.3x | 10/10 | 15.1 | 16.2x | 7.79 | no | | |
| array_foreach | 2000 | 152.3 | 17.4 | 8.7x | 10/10 | 7.6 | 19.9x | 3.49 | no | | |
| call | 2000 | 138.9 | 15.3 | 9.1x | 10/10 | 6.2 | 22.5x | 3.06 | no | 1.89 | |
| recursion | 5167 | 115.7 | 13.4 | 8.6x | 10/10 | 5.0 | 23.2x | 2.69 | no | 1.16 | 4.95 |
| method | 2000 | 386.5 | 32.3 | 12.0x | 10/10 | 7.3 | 52.8x | 6.46 | no | | |
| closure | 2000 | 294.1 | 23.3 | 12.6x | 10/10 | 12.4 | 23.7x | 4.66 | no | | |
| generator | 2000 | 238.5 | 31.4 | 7.6x | 10/10 | 25.0 | 9.5x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3207 ns, PHP 10 ns.
