| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.1 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.31 | no | 3.75 | 13.02 |
| float | 2000 | 47.8 | 13.7 | 3.5x | 10/10 | 1.6 | 29.5x | 2.74 | no | 1.92 | 6.51 |
| concat | 2000 | 804.3 | 107.1 | 7.5x | 10/10 | 65.7 | 12.3x | 21.42 | no | | |
| array_rw | 2000 | 219.6 | 25.9 | 8.5x | 10/10 | 7.2 | 30.7x | 5.18 | no | | |
| array_assoc | 2000 | 345.0 | 51.8 | 6.7x | 10/10 | 16.8 | 20.5x | 10.37 | no | | |
| array_foreach | 2000 | 202.2 | 21.1 | 9.6x | 10/10 | 7.6 | 26.6x | 4.21 | no | | |
| call | 2000 | 204.2 | 17.8 | 11.5x | 10/10 | 5.9 | 34.7x | 3.56 | no | 1.97 | |
| recursion | 5167 | 168.4 | 15.9 | 10.6x | 10/10 | 7.4 | 22.8x | 3.18 | no | 1.18 | 6.90 |
| method | 2000 | 529.2 | 39.4 | 13.4x | 10/10 | 10.0 | 53.0x | 7.88 | no | | |
| closure | 2000 | 395.1 | 28.6 | 13.8x | 10/10 | 12.5 | 31.5x | 5.71 | no | | |
| generator | 2000 | 341.9 | 36.6 | 9.3x | 10/10 | 30.6 | 11.2x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4235 ns, PHP 11 ns.
