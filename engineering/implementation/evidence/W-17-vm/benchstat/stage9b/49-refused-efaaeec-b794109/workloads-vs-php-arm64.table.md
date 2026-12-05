| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.7 | 16.5 | 2.7x | 10/10 | 4.1 | 11.0x | 3.31 | no | 3.75 | 15.26 |
| float | 2000 | 41.7 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 796.8 | 107.0 | 7.4x | 10/10 | 65.6 | 12.2x | 21.40 | no | | |
| array_rw | 2000 | 216.6 | 25.8 | 8.4x | 10/10 | 7.2 | 30.3x | 5.17 | no | | |
| array_assoc | 2000 | 344.9 | 51.6 | 6.7x | 10/10 | 16.7 | 20.7x | 10.32 | no | | |
| array_foreach | 2000 | 198.3 | 21.1 | 9.4x | 10/10 | 7.5 | 26.3x | 4.21 | no | | |
| call | 2000 | 67.2 | 17.8 | 3.8x | 10/10 | 5.9 | 11.4x | 3.56 | no | 1.96 | |
| recursion | 5167 | 165.6 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 526.0 | 39.4 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 391.1 | 28.4 | 13.7x | 10/10 | 12.5 | 31.2x | 5.69 | no | | |
| generator | 2000 | 336.8 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4129 ns, PHP 11 ns.
