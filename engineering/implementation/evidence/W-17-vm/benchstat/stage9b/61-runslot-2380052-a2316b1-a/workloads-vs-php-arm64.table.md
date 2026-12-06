| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.8 | 13.7 | 2.6x | 10/10 | 4.7 | 7.6x | 2.74 | no | 3.79 | 11.27 |
| float | 2000 | 36.5 | 12.1 | 3.0x | 10/10 | 1.7 | 21.3x | 2.42 | no | 2.05 | 5.97 |
| concat | 2000 | 591.5 | 69.2 | 8.5x | 10/10 | 48.0 | 12.3x | 13.84 | no | | |
| array_rw | 2000 | 159.6 | 23.7 | 6.7x | 10/10 | 6.6 | 24.1x | 4.74 | no | | |
| array_assoc | 2000 | 245.4 | 39.0 | 6.3x | 10/10 | 15.1 | 16.2x | 7.79 | no | | |
| array_foreach | 2000 | 151.4 | 17.4 | 8.7x | 10/10 | 7.6 | 19.9x | 3.49 | no | | |
| call | 2000 | 52.3 | 15.3 | 3.4x | 10/10 | 6.2 | 8.5x | 3.06 | no | 1.88 | |
| recursion | 5167 | 25.5 | 13.4 | 1.9x | 10/10 | 5.0 | 5.1x | 2.69 | no | 1.16 | 5.62 |
| method | 2000 | 135.2 | 32.3 | 4.2x | 10/10 | 7.3 | 18.5x | 6.46 | no | | |
| closure | 2000 | 65.8 | 23.3 | 2.8x | 10/10 | 12.4 | 5.3x | 4.65 | no | | |
| generator | 2000 | 244.8 | 31.5 | 7.8x | 10/10 | 25.0 | 9.8x | 6.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3246 ns, PHP 10 ns.
