| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.4 | 16.6 | 2.7x | 10/10 | 4.1 | 10.9x | 3.32 | no | 3.75 | 12.99 |
| float | 2000 | 47.9 | 13.7 | 3.5x | 10/10 | 1.6 | 29.5x | 2.74 | no | 1.92 | 6.51 |
| concat | 2000 | 805.6 | 107.1 | 7.5x | 10/10 | 65.7 | 12.3x | 21.42 | no | | |
| array_rw | 2000 | 284.3 | 26.0 | 10.9x | 10/10 | 7.2 | 39.7x | 5.19 | no | | |
| array_assoc | 2000 | 691.5 | 51.7 | 13.4x | 10/10 | 16.8 | 41.2x | 10.34 | no | | |
| array_foreach | 2000 | 236.4 | 21.1 | 11.2x | 10/10 | 7.7 | 30.5x | 4.21 | no | | |
| call | 2000 | 204.2 | 17.8 | 11.5x | 10/10 | 5.9 | 34.6x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.6 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 6.90 |
| method | 2000 | 533.6 | 39.4 | 13.5x | 10/10 | 10.0 | 53.4x | 7.88 | no | | |
| closure | 2000 | 402.7 | 28.4 | 14.2x | 10/10 | 12.6 | 32.1x | 5.68 | no | | |
| generator | 2000 | 335.9 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.32 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4262 ns, PHP 11 ns.
