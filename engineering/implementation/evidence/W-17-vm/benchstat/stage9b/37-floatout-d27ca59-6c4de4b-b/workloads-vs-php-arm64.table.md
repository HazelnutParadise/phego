| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.6 | 16.5 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.08 |
| float | 2000 | 41.6 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 790.0 | 107.0 | 7.4x | 10/10 | 65.7 | 12.0x | 21.39 | no | | |
| array_rw | 2000 | 219.1 | 25.7 | 8.5x | 10/10 | 7.1 | 30.7x | 5.15 | no | | |
| array_assoc | 2000 | 350.7 | 51.8 | 6.8x | 10/10 | 16.8 | 20.9x | 10.35 | no | | |
| array_foreach | 2000 | 201.1 | 21.0 | 9.6x | 10/10 | 7.6 | 26.5x | 4.21 | no | | |
| call | 2000 | 203.8 | 17.8 | 11.4x | 10/10 | 5.9 | 34.7x | 3.56 | no | 1.97 | |
| recursion | 5167 | 164.9 | 15.9 | 10.4x | 10/10 | 7.4 | 22.3x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 526.0 | 39.4 | 13.4x | 10/10 | 10.0 | 52.8x | 7.87 | no | | |
| closure | 2000 | 393.6 | 28.5 | 13.8x | 10/10 | 12.5 | 31.4x | 5.71 | no | | |
| generator | 2000 | 334.0 | 36.6 | 9.1x | 10/10 | 30.6 | 10.9x | 7.33 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4154 ns, PHP 11 ns.
