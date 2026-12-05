| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.3 | 16.6 | 2.6x | 10/10 | 4.1 | 10.6x | 3.32 | no | 3.75 | 13.01 |
| float | 2000 | 48.8 | 13.7 | 3.6x | 10/10 | 1.6 | 30.1x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 787.0 | 107.1 | 7.3x | 10/10 | 65.6 | 12.0x | 21.42 | no | | |
| array_rw | 2000 | 211.3 | 26.0 | 8.1x | 10/10 | 7.2 | 29.5x | 5.20 | no | | |
| array_assoc | 2000 | 343.9 | 51.8 | 6.6x | 10/10 | 16.8 | 20.5x | 10.35 | no | | |
| array_foreach | 2000 | 196.7 | 21.1 | 9.3x | 10/10 | 7.5 | 26.2x | 4.21 | no | | |
| call | 2000 | 203.1 | 17.8 | 11.4x | 10/10 | 5.9 | 34.5x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.0 | 15.9 | 10.4x | 10/10 | 7.4 | 22.3x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 525.3 | 39.4 | 13.3x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 393.4 | 28.5 | 13.8x | 10/10 | 12.5 | 31.4x | 5.70 | no | | |
| generator | 2000 | 334.3 | 36.5 | 9.1x | 10/10 | 30.5 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4130 ns, PHP 11 ns.
