| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.6x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.07 |
| float | 2000 | 47.9 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 790.1 | 107.1 | 7.4x | 10/10 | 65.5 | 12.1x | 21.42 | no | | |
| array_rw | 2000 | 212.6 | 26.0 | 8.2x | 10/10 | 7.1 | 29.8x | 5.20 | no | | |
| array_assoc | 2000 | 329.4 | 51.8 | 6.4x | 10/10 | 16.8 | 19.6x | 10.35 | no | | |
| array_foreach | 2000 | 190.5 | 21.0 | 9.1x | 10/10 | 7.6 | 25.1x | 4.21 | no | | |
| call | 2000 | 202.6 | 17.8 | 11.4x | 10/10 | 5.9 | 34.4x | 3.56 | no | 1.97 | |
| recursion | 5167 | 165.9 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 6.88 |
| method | 2000 | 525.5 | 39.3 | 13.4x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 393.1 | 28.6 | 13.8x | 10/10 | 12.5 | 31.5x | 5.71 | no | | |
| generator | 2000 | 333.4 | 36.5 | 9.1x | 10/10 | 30.7 | 10.9x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4241 ns, PHP 11 ns.
