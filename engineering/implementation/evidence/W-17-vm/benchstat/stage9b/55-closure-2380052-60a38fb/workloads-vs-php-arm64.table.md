| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.16 |
| float | 2000 | 42.4 | 13.7 | 3.1x | 10/10 | 1.6 | 26.2x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 797.1 | 107.1 | 7.4x | 10/10 | 65.5 | 12.2x | 21.43 | no | | |
| array_rw | 2000 | 218.2 | 26.0 | 8.4x | 10/10 | 7.2 | 30.5x | 5.20 | no | | |
| array_assoc | 2000 | 348.8 | 51.6 | 6.8x | 10/10 | 16.8 | 20.8x | 10.32 | no | | |
| array_foreach | 2000 | 201.5 | 21.0 | 9.6x | 10/10 | 7.5 | 26.7x | 4.21 | no | | |
| call | 2000 | 72.1 | 17.8 | 4.0x | 10/10 | 5.9 | 12.2x | 3.56 | no | 1.96 | |
| recursion | 5167 | 36.0 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 526.8 | 39.3 | 13.4x | 10/10 | 10.0 | 52.8x | 7.87 | no | | |
| closure | 2000 | 84.5 | 28.5 | 3.0x | 10/10 | 12.5 | 6.8x | 5.70 | no | | |
| generator | 2000 | 339.1 | 36.6 | 9.3x | 10/10 | 30.6 | 11.1x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4106 ns, PHP 11 ns.
