| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.0 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.12 |
| float | 2000 | 47.6 | 13.7 | 3.5x | 10/10 | 1.6 | 29.4x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 801.9 | 107.0 | 7.5x | 10/10 | 65.6 | 12.2x | 21.40 | no | | |
| array_rw | 2000 | 217.1 | 25.8 | 8.4x | 10/10 | 7.1 | 30.4x | 5.17 | no | | |
| array_assoc | 2000 | 344.1 | 51.7 | 6.7x | 10/10 | 16.8 | 20.5x | 10.33 | no | | |
| array_foreach | 2000 | 200.4 | 21.1 | 9.5x | 10/10 | 7.5 | 26.6x | 4.21 | no | | |
| call | 2000 | 203.8 | 17.9 | 11.4x | 10/10 | 5.9 | 34.5x | 3.58 | no | 1.97 | |
| recursion | 5167 | 167.8 | 15.9 | 10.6x | 10/10 | 7.4 | 22.7x | 3.17 | no | 1.18 | 6.88 |
| method | 2000 | 528.3 | 39.4 | 13.4x | 10/10 | 10.0 | 52.9x | 7.88 | no | | |
| closure | 2000 | 393.8 | 28.5 | 13.8x | 10/10 | 12.5 | 31.5x | 5.71 | no | | |
| generator | 2000 | 340.5 | 36.5 | 9.3x | 10/10 | 30.6 | 11.1x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4140 ns, PHP 11 ns.
