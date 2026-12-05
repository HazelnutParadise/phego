| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.05 |
| float | 2000 | 41.6 | 13.7 | 3.0x | 10/10 | 1.6 | 25.7x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 793.0 | 106.9 | 7.4x | 10/10 | 65.6 | 12.1x | 21.39 | no | | |
| array_rw | 2000 | 213.2 | 25.7 | 8.3x | 10/10 | 7.1 | 29.9x | 5.14 | no | | |
| array_assoc | 2000 | 344.1 | 51.7 | 6.7x | 10/10 | 16.8 | 20.5x | 10.35 | no | | |
| array_foreach | 2000 | 197.0 | 21.0 | 9.4x | 10/10 | 7.5 | 26.1x | 4.21 | no | | |
| call | 2000 | 66.2 | 17.8 | 3.7x | 10/10 | 5.9 | 11.2x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.7 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 523.7 | 39.4 | 13.3x | 10/10 | 10.0 | 52.5x | 7.88 | no | | |
| closure | 2000 | 393.0 | 28.5 | 13.8x | 10/10 | 12.5 | 31.4x | 5.69 | no | | |
| generator | 2000 | 335.2 | 36.7 | 9.1x | 10/10 | 30.5 | 11.0x | 7.34 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4060 ns, PHP 11 ns.
