| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.6 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.01 |
| float | 2000 | 42.2 | 13.7 | 3.1x | 10/10 | 1.6 | 26.1x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 795.3 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.41 | no | | |
| array_rw | 2000 | 210.8 | 26.0 | 8.1x | 10/10 | 7.1 | 29.5x | 5.19 | no | | |
| array_assoc | 2000 | 344.0 | 51.7 | 6.6x | 10/10 | 16.8 | 20.5x | 10.35 | no | | |
| array_foreach | 2000 | 193.8 | 21.1 | 9.2x | 10/10 | 7.6 | 25.6x | 4.21 | no | | |
| call | 2000 | 66.5 | 17.8 | 3.7x | 10/10 | 5.9 | 11.3x | 3.56 | no | 1.97 | |
| recursion | 5167 | 35.8 | 15.9 | 2.3x | 10/10 | 7.4 | 4.8x | 3.17 | no | 1.18 | 6.90 |
| method | 2000 | 170.0 | 39.4 | 4.3x | 10/10 | 10.0 | 17.0x | 7.87 | no | | |
| closure | 2000 | 85.0 | 28.6 | 3.0x | 10/10 | 12.5 | 6.8x | 5.71 | no | | |
| generator | 2000 | 337.8 | 36.7 | 9.2x | 10/10 | 30.7 | 11.0x | 7.34 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4118 ns, PHP 11 ns.
