| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.12 |
| float | 2000 | 42.4 | 13.7 | 3.1x | 10/10 | 1.6 | 26.2x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 793.9 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 214.3 | 26.0 | 8.3x | 10/10 | 7.1 | 30.0x | 5.19 | no | | |
| array_assoc | 2000 | 345.5 | 51.8 | 6.7x | 10/10 | 16.7 | 20.6x | 10.35 | no | | |
| array_foreach | 2000 | 196.3 | 21.1 | 9.3x | 10/10 | 7.6 | 25.9x | 4.21 | no | | |
| call | 2000 | 67.0 | 17.8 | 3.8x | 10/10 | 5.9 | 11.4x | 3.57 | no | 1.96 | |
| recursion | 5167 | 164.8 | 15.9 | 10.4x | 10/10 | 7.4 | 22.3x | 3.18 | no | 1.18 | 7.21 |
| method | 2000 | 525.3 | 39.2 | 13.4x | 10/10 | 10.0 | 52.7x | 7.84 | no | | |
| closure | 2000 | 391.9 | 28.4 | 13.8x | 10/10 | 12.5 | 31.3x | 5.69 | no | | |
| generator | 2000 | 336.8 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4104 ns, PHP 11 ns.
