| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.05 |
| float | 2000 | 50.8 | 13.7 | 3.7x | 10/10 | 1.6 | 31.4x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 791.7 | 107.1 | 7.4x | 10/10 | 65.6 | 12.1x | 21.41 | no | | |
| array_rw | 2000 | 212.4 | 26.0 | 8.2x | 10/10 | 7.1 | 29.7x | 5.20 | no | | |
| array_assoc | 2000 | 343.7 | 51.7 | 6.6x | 10/10 | 16.8 | 20.5x | 10.34 | no | | |
| array_foreach | 2000 | 196.5 | 21.1 | 9.3x | 10/10 | 7.6 | 25.9x | 4.21 | no | | |
| call | 2000 | 203.4 | 17.8 | 11.4x | 10/10 | 5.9 | 34.6x | 3.55 | no | 1.96 | |
| recursion | 5167 | 165.8 | 15.9 | 10.5x | 10/10 | 7.4 | 22.4x | 3.17 | no | 1.18 | 7.21 |
| method | 2000 | 526.3 | 39.4 | 13.4x | 10/10 | 10.0 | 52.8x | 7.88 | no | | |
| closure | 2000 | 392.1 | 28.5 | 13.8x | 10/10 | 12.5 | 31.3x | 5.70 | no | | |
| generator | 2000 | 335.5 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4056 ns, PHP 11 ns.
