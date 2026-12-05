| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.02 |
| float | 2000 | 41.7 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 790.4 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.41 | no | | |
| array_rw | 2000 | 215.3 | 25.9 | 8.3x | 10/10 | 7.1 | 30.1x | 5.17 | no | | |
| array_assoc | 2000 | 349.6 | 51.6 | 6.8x | 10/10 | 16.8 | 20.8x | 10.32 | no | | |
| array_foreach | 2000 | 198.7 | 21.0 | 9.5x | 10/10 | 7.5 | 26.4x | 4.21 | no | | |
| call | 2000 | 203.9 | 17.8 | 11.5x | 10/10 | 5.9 | 34.6x | 3.55 | no | 1.97 | |
| recursion | 5167 | 164.8 | 15.9 | 10.4x | 10/10 | 7.4 | 22.3x | 3.17 | no | 1.18 | 6.90 |
| method | 2000 | 526.1 | 39.5 | 13.3x | 10/10 | 10.0 | 52.8x | 7.90 | no | | |
| closure | 2000 | 393.5 | 28.5 | 13.8x | 10/10 | 12.5 | 31.4x | 5.71 | no | | |
| generator | 2000 | 334.1 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4162 ns, PHP 11 ns.
