| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.6x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 12.99 |
| float | 2000 | 42.4 | 13.7 | 3.1x | 10/10 | 1.6 | 26.2x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 791.5 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.39 | no | | |
| array_rw | 2000 | 220.6 | 25.8 | 8.5x | 10/10 | 7.2 | 30.8x | 5.16 | no | | |
| array_assoc | 2000 | 350.1 | 51.6 | 6.8x | 10/10 | 16.7 | 20.9x | 10.32 | no | | |
| array_foreach | 2000 | 203.8 | 21.0 | 9.7x | 10/10 | 7.6 | 26.8x | 4.21 | no | | |
| call | 2000 | 66.8 | 17.8 | 3.7x | 10/10 | 5.9 | 11.3x | 3.57 | no | 1.97 | |
| recursion | 5167 | 36.1 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 170.4 | 39.4 | 4.3x | 10/10 | 10.0 | 17.1x | 7.87 | no | | |
| closure | 2000 | 85.6 | 28.6 | 3.0x | 10/10 | 12.5 | 6.8x | 5.71 | no | | |
| generator | 2000 | 339.5 | 36.5 | 9.3x | 10/10 | 30.6 | 11.1x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4400 ns, PHP 11 ns.
