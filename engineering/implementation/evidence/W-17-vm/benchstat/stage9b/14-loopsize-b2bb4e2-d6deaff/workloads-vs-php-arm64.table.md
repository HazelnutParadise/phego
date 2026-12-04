| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.4 | 13.7 | 2.6x | 10/10 | 4.7 | 7.5x | 2.74 | no | 3.79 | 9.29 |
| float | 2000 | 37.9 | 12.1 | 3.1x | 10/10 | 1.7 | 22.2x | 2.42 | no | 2.05 | 5.18 |
| concat | 2000 | 599.1 | 69.2 | 8.7x | 10/10 | 47.9 | 12.5x | 13.84 | no | | |
| array_rw | 2000 | 193.0 | 23.6 | 8.2x | 10/10 | 6.6 | 29.0x | 4.73 | no | | |
| array_assoc | 2000 | 514.1 | 38.9 | 13.2x | 10/10 | 15.1 | 34.0x | 7.79 | no | | |
| array_foreach | 2000 | 176.0 | 17.4 | 10.1x | 10/10 | 7.9 | 22.4x | 3.49 | no | | |
| call | 2000 | 139.2 | 15.3 | 9.1x | 10/10 | 6.2 | 22.5x | 3.07 | no | 1.89 | |
| recursion | 5167 | 115.1 | 13.5 | 8.5x | 10/10 | 5.0 | 23.1x | 2.69 | no | 1.16 | 4.95 |
| method | 2000 | 386.7 | 32.3 | 12.0x | 10/10 | 7.3 | 52.8x | 6.46 | no | | |
| closure | 2000 | 294.5 | 23.2 | 12.7x | 10/10 | 12.4 | 23.7x | 4.65 | no | | |
| generator | 2000 | 236.0 | 31.4 | 7.5x | 10/10 | 25.0 | 9.4x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3254 ns, PHP 10 ns.
