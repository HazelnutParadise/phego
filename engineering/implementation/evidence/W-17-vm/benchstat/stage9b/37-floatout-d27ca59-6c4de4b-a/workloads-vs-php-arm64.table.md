| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.7 | 13.7 | 2.6x | 10/10 | 4.7 | 7.5x | 2.74 | no | 3.78 | 9.29 |
| float | 2000 | 34.4 | 12.1 | 2.8x | 10/10 | 1.7 | 20.1x | 2.42 | no | 2.05 | 5.18 |
| concat | 2000 | 593.9 | 69.2 | 8.6x | 10/10 | 48.0 | 12.4x | 13.85 | no | | |
| array_rw | 2000 | 160.5 | 23.7 | 6.8x | 10/10 | 6.5 | 24.8x | 4.74 | no | | |
| array_assoc | 2000 | 244.6 | 38.9 | 6.3x | 10/10 | 15.2 | 16.1x | 7.78 | no | | |
| array_foreach | 2000 | 151.2 | 17.4 | 8.7x | 10/10 | 7.8 | 19.4x | 3.49 | no | | |
| call | 2000 | 138.7 | 15.3 | 9.1x | 10/10 | 6.2 | 22.4x | 3.06 | no | 1.89 | |
| recursion | 5167 | 115.6 | 13.4 | 8.6x | 10/10 | 5.0 | 23.2x | 2.69 | no | 1.16 | 4.94 |
| method | 2000 | 386.6 | 32.3 | 12.0x | 10/10 | 7.3 | 52.8x | 6.45 | no | | |
| closure | 2000 | 294.4 | 23.3 | 12.7x | 10/10 | 12.5 | 23.6x | 4.65 | no | | |
| generator | 2000 | 238.2 | 31.4 | 7.6x | 10/10 | 25.0 | 9.5x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3210 ns, PHP 10 ns.
