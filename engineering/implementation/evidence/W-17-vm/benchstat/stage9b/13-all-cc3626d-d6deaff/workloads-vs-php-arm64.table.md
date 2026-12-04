| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.6 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.27 |
| float | 2000 | 48.0 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 798.2 | 107.1 | 7.5x | 10/10 | 65.6 | 12.2x | 21.42 | no | | |
| array_rw | 2000 | 274.4 | 25.8 | 10.6x | 10/10 | 7.1 | 38.4x | 5.17 | no | | |
| array_assoc | 2000 | 689.2 | 51.7 | 13.3x | 10/10 | 16.8 | 41.1x | 10.33 | no | | |
| array_foreach | 2000 | 227.3 | 21.0 | 10.8x | 10/10 | 7.6 | 29.9x | 4.21 | no | | |
| call | 2000 | 201.2 | 17.9 | 11.3x | 10/10 | 5.9 | 34.2x | 3.57 | no | 1.96 | |
| recursion | 5167 | 163.7 | 15.9 | 10.3x | 10/10 | 7.4 | 22.1x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 526.8 | 39.4 | 13.4x | 10/10 | 10.0 | 52.8x | 7.88 | no | | |
| closure | 2000 | 394.9 | 28.5 | 13.9x | 10/10 | 12.5 | 31.6x | 5.69 | no | | |
| generator | 2000 | 334.2 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4206 ns, PHP 11 ns.
