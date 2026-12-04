| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.09 |
| float | 2000 | 48.0 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 796.0 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.39 | no | | |
| array_rw | 2000 | 279.6 | 25.9 | 10.8x | 10/10 | 7.2 | 39.1x | 5.17 | no | | |
| array_assoc | 2000 | 693.7 | 51.6 | 13.4x | 10/10 | 16.7 | 41.5x | 10.32 | no | | |
| array_foreach | 2000 | 232.3 | 21.0 | 11.0x | 10/10 | 7.6 | 30.6x | 4.21 | no | | |
| call | 2000 | 203.1 | 17.8 | 11.4x | 10/10 | 5.9 | 34.5x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.2 | 15.9 | 10.4x | 10/10 | 7.4 | 22.3x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 529.9 | 39.4 | 13.4x | 10/10 | 10.0 | 53.1x | 7.88 | no | | |
| closure | 2000 | 394.8 | 28.6 | 13.8x | 10/10 | 12.5 | 31.5x | 5.73 | no | | |
| generator | 2000 | 333.4 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4190 ns, PHP 11 ns.
