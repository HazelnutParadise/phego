| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.1 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.04 |
| float | 2000 | 48.0 | 13.7 | 3.5x | 10/10 | 1.6 | 29.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 790.7 | 107.0 | 7.4x | 10/10 | 65.6 | 12.0x | 21.39 | no | | |
| array_rw | 2000 | 211.4 | 25.9 | 8.2x | 10/10 | 7.2 | 29.6x | 5.18 | no | | |
| array_assoc | 2000 | 343.4 | 51.6 | 6.7x | 10/10 | 16.8 | 20.5x | 10.32 | no | | |
| array_foreach | 2000 | 194.6 | 21.0 | 9.3x | 10/10 | 7.5 | 25.9x | 4.20 | no | | |
| call | 2000 | 202.5 | 17.8 | 11.4x | 10/10 | 5.9 | 34.3x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.7 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 6.88 |
| method | 2000 | 525.4 | 39.4 | 13.3x | 10/10 | 10.0 | 52.7x | 7.88 | no | | |
| closure | 2000 | 393.3 | 28.5 | 13.8x | 10/10 | 12.5 | 31.4x | 5.70 | no | | |
| generator | 2000 | 332.5 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4210 ns, PHP 11 ns.
