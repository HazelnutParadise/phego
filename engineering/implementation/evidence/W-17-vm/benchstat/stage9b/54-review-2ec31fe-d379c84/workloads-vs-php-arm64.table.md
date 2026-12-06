| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 12.85 |
| float | 2000 | 42.3 | 13.6 | 3.1x | 10/10 | 1.6 | 26.1x | 2.73 | no | 1.92 | 6.50 |
| concat | 2000 | 798.4 | 107.1 | 7.5x | 10/10 | 65.6 | 12.2x | 21.41 | no | | |
| array_rw | 2000 | 215.3 | 25.8 | 8.3x | 10/10 | 7.1 | 30.1x | 5.17 | no | | |
| array_assoc | 2000 | 345.3 | 51.7 | 6.7x | 10/10 | 16.8 | 20.6x | 10.34 | no | | |
| array_foreach | 2000 | 198.8 | 21.1 | 9.4x | 10/10 | 7.5 | 26.5x | 4.21 | no | | |
| call | 2000 | 66.8 | 17.8 | 3.7x | 10/10 | 5.9 | 11.3x | 3.56 | no | 1.97 | |
| recursion | 5167 | 35.9 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 525.3 | 39.3 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 393.8 | 28.4 | 13.9x | 10/10 | 12.5 | 31.4x | 5.68 | no | | |
| generator | 2000 | 337.7 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.32 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4096 ns, PHP 11 ns.
