| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.0 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.31 | no | 3.75 | 12.94 |
| float | 2000 | 47.0 | 13.7 | 3.4x | 10/10 | 1.6 | 29.0x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 788.5 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.40 | no | | |
| array_rw | 2000 | 216.1 | 25.8 | 8.4x | 10/10 | 7.1 | 30.2x | 5.16 | no | | |
| array_assoc | 2000 | 344.2 | 51.7 | 6.7x | 10/10 | 16.7 | 20.6x | 10.34 | no | | |
| array_foreach | 2000 | 199.1 | 21.0 | 9.5x | 10/10 | 7.5 | 26.4x | 4.21 | no | | |
| call | 2000 | 203.2 | 17.8 | 11.4x | 10/10 | 5.9 | 34.5x | 3.55 | no | 1.97 | |
| recursion | 5167 | 165.4 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.17 | no | 1.18 | 6.90 |
| method | 2000 | 525.3 | 39.4 | 13.3x | 10/10 | 10.0 | 52.6x | 7.87 | no | | |
| closure | 2000 | 392.0 | 28.5 | 13.8x | 10/10 | 12.5 | 31.3x | 5.70 | no | | |
| generator | 2000 | 335.3 | 36.5 | 9.2x | 10/10 | 30.5 | 11.0x | 7.29 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4105 ns, PHP 11 ns.
