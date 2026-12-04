| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.7 | 13.7 | 2.6x | 10/10 | 4.7 | 7.5x | 2.74 | no | 3.78 | 9.30 |
| float | 2000 | 38.1 | 12.1 | 3.2x | 10/10 | 1.7 | 22.3x | 2.42 | no | 2.05 | 5.17 |
| concat | 2000 | 594.6 | 69.2 | 8.6x | 10/10 | 48.0 | 12.4x | 13.84 | no | | |
| array_rw | 2000 | 196.4 | 23.6 | 8.3x | 10/10 | 6.6 | 29.7x | 4.73 | no | | |
| array_assoc | 2000 | 521.7 | 38.9 | 13.4x | 10/10 | 15.2 | 34.4x | 7.78 | no | | |
| array_foreach | 2000 | 179.5 | 17.5 | 10.3x | 10/10 | 7.8 | 23.1x | 3.49 | no | | |
| call | 2000 | 136.0 | 15.3 | 8.9x | 10/10 | 6.2 | 22.0x | 3.06 | no | 1.89 | |
| recursion | 5167 | 111.4 | 13.4 | 8.3x | 10/10 | 5.0 | 22.3x | 2.69 | no | 1.16 | 4.94 |
| method | 2000 | 379.6 | 32.3 | 11.8x | 10/10 | 7.3 | 51.8x | 6.46 | no | | |
| closure | 2000 | 291.9 | 23.3 | 12.5x | 10/10 | 12.4 | 23.5x | 4.65 | no | | |
| generator | 2000 | 235.5 | 31.4 | 7.5x | 10/10 | 25.1 | 9.4x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3318 ns, PHP 10 ns.
