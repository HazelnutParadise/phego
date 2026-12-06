| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.14 |
| float | 2000 | 42.1 | 13.7 | 3.1x | 10/10 | 1.6 | 26.0x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 796.3 | 107.1 | 7.4x | 10/10 | 65.6 | 12.1x | 21.41 | no | | |
| array_rw | 2000 | 216.0 | 25.8 | 8.4x | 10/10 | 7.1 | 30.2x | 5.16 | no | | |
| array_assoc | 2000 | 345.9 | 51.8 | 6.7x | 10/10 | 16.8 | 20.6x | 10.35 | no | | |
| array_foreach | 2000 | 198.2 | 21.0 | 9.4x | 10/10 | 7.5 | 26.4x | 4.21 | no | | |
| call | 2000 | 67.2 | 17.8 | 3.8x | 10/10 | 5.9 | 11.4x | 3.57 | no | 1.96 | |
| recursion | 5167 | 63.6 | 15.9 | 4.0x | 10/10 | 7.4 | 8.6x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 525.6 | 39.3 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 391.2 | 28.3 | 13.8x | 10/10 | 12.5 | 31.2x | 5.67 | no | | |
| generator | 2000 | 338.4 | 36.7 | 9.2x | 10/10 | 30.6 | 11.0x | 7.35 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4657 ns, PHP 11 ns.
