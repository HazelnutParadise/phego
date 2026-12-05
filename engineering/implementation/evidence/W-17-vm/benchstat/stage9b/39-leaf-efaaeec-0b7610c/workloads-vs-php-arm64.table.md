| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.02 |
| float | 2000 | 42.6 | 13.7 | 3.1x | 10/10 | 1.6 | 26.3x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 788.0 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.40 | no | | |
| array_rw | 2000 | 213.8 | 25.7 | 8.3x | 10/10 | 7.1 | 29.9x | 5.14 | no | | |
| array_assoc | 2000 | 347.5 | 51.7 | 6.7x | 10/10 | 16.8 | 20.7x | 10.35 | no | | |
| array_foreach | 2000 | 200.3 | 21.0 | 9.5x | 10/10 | 7.5 | 26.6x | 4.21 | no | | |
| call | 2000 | 76.5 | 17.8 | 4.3x | 10/10 | 5.9 | 13.0x | 3.56 | no | 1.96 | |
| recursion | 5167 | 166.0 | 15.9 | 10.4x | 10/10 | 7.4 | 22.5x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 525.5 | 39.3 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 391.9 | 28.4 | 13.8x | 10/10 | 12.5 | 31.3x | 5.69 | no | | |
| generator | 2000 | 335.0 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4160 ns, PHP 11 ns.
