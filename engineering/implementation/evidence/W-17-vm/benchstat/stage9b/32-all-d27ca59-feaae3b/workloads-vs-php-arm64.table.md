| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.7 | 13.7 | 2.6x | 10/10 | 4.7 | 7.5x | 2.74 | no | 3.79 | 11.26 |
| float | 2000 | 37.1 | 12.1 | 3.1x | 10/10 | 1.7 | 21.7x | 2.42 | no | 2.05 | 5.97 |
| concat | 2000 | 594.7 | 69.2 | 8.6x | 10/10 | 48.1 | 12.4x | 13.84 | no | | |
| array_rw | 2000 | 161.4 | 23.6 | 6.8x | 10/10 | 6.5 | 24.8x | 4.72 | no | | |
| array_assoc | 2000 | 245.2 | 39.0 | 6.3x | 10/10 | 15.1 | 16.2x | 7.80 | no | | |
| array_foreach | 2000 | 151.8 | 17.5 | 8.7x | 10/10 | 7.8 | 19.4x | 3.50 | no | | |
| call | 2000 | 139.3 | 15.3 | 9.1x | 10/10 | 6.2 | 22.5x | 3.06 | no | 1.88 | |
| recursion | 5167 | 115.9 | 13.4 | 8.6x | 10/10 | 5.0 | 23.2x | 2.69 | no | 1.16 | 5.61 |
| method | 2000 | 384.8 | 32.3 | 11.9x | 10/10 | 7.3 | 52.5x | 6.45 | no | | |
| closure | 2000 | 291.4 | 23.3 | 12.5x | 10/10 | 12.4 | 23.5x | 4.65 | no | | |
| generator | 2000 | 237.9 | 31.4 | 7.6x | 10/10 | 24.9 | 9.5x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3276 ns, PHP 10 ns.
