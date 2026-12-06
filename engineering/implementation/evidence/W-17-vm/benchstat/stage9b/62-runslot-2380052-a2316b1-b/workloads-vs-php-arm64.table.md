| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.2 | 13.7 | 2.6x | 10/10 | 4.7 | 7.6x | 2.74 | no | 3.79 | 11.27 |
| float | 2000 | 36.9 | 12.1 | 3.1x | 10/10 | 1.7 | 21.6x | 2.42 | no | 2.05 | 5.97 |
| concat | 2000 | 594.1 | 69.2 | 8.6x | 10/10 | 48.0 | 12.4x | 13.83 | no | | |
| array_rw | 2000 | 160.4 | 23.6 | 6.8x | 10/10 | 6.5 | 24.5x | 4.73 | no | | |
| array_assoc | 2000 | 246.3 | 38.9 | 6.3x | 10/10 | 15.1 | 16.3x | 7.78 | no | | |
| array_foreach | 2000 | 152.1 | 17.5 | 8.7x | 10/10 | 7.9 | 19.3x | 3.49 | no | | |
| call | 2000 | 52.7 | 15.4 | 3.4x | 10/10 | 6.2 | 8.5x | 3.07 | no | 1.88 | |
| recursion | 5167 | 25.6 | 13.4 | 1.9x | 10/10 | 5.0 | 5.1x | 2.69 | no | 1.16 | 5.62 |
| method | 2000 | 135.5 | 32.3 | 4.2x | 10/10 | 7.3 | 18.5x | 6.46 | no | | |
| closure | 2000 | 66.1 | 23.3 | 2.8x | 10/10 | 12.4 | 5.3x | 4.65 | no | | |
| generator | 2000 | 245.7 | 31.4 | 7.8x | 10/10 | 25.0 | 9.8x | 6.28 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3222 ns, PHP 10 ns.
