| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.25 |
| float | 2000 | 42.3 | 13.7 | 3.1x | 10/10 | 1.6 | 26.1x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 794.3 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.41 | no | | |
| array_rw | 2000 | 213.0 | 25.7 | 8.3x | 10/10 | 7.1 | 29.8x | 5.13 | no | | |
| array_assoc | 2000 | 345.5 | 51.8 | 6.7x | 10/10 | 16.7 | 20.6x | 10.35 | no | | |
| array_foreach | 2000 | 195.9 | 21.1 | 9.3x | 10/10 | 7.6 | 25.9x | 4.21 | no | | |
| call | 2000 | 66.2 | 17.8 | 3.7x | 10/10 | 5.9 | 11.2x | 3.57 | no | 1.96 | |
| recursion | 5167 | 165.3 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 524.6 | 39.4 | 13.3x | 10/10 | 10.0 | 52.6x | 7.89 | no | | |
| closure | 2000 | 393.2 | 28.5 | 13.8x | 10/10 | 12.5 | 31.5x | 5.69 | no | | |
| generator | 2000 | 336.6 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4098 ns, PHP 11 ns.
