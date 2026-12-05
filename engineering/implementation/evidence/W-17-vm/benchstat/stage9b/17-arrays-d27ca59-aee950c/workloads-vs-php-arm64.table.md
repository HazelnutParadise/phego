| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.5 | 16.6 | 2.6x | 10/10 | 4.1 | 10.6x | 3.32 | no | 3.75 | 13.16 |
| float | 2000 | 48.5 | 13.7 | 3.5x | 10/10 | 1.6 | 29.9x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 798.9 | 107.0 | 7.5x | 10/10 | 65.6 | 12.2x | 21.40 | no | | |
| array_rw | 2000 | 215.0 | 26.0 | 8.3x | 10/10 | 7.2 | 30.1x | 5.20 | no | | |
| array_assoc | 2000 | 696.4 | 51.8 | 13.5x | 10/10 | 16.7 | 41.6x | 10.35 | no | | |
| array_foreach | 2000 | 230.0 | 21.0 | 10.9x | 10/10 | 7.5 | 30.6x | 4.21 | no | | |
| call | 2000 | 203.2 | 17.8 | 11.4x | 10/10 | 5.9 | 34.5x | 3.56 | no | 1.97 | |
| recursion | 5167 | 167.2 | 15.9 | 10.5x | 10/10 | 7.4 | 22.6x | 3.19 | no | 1.18 | 6.89 |
| method | 2000 | 528.0 | 39.4 | 13.4x | 10/10 | 10.0 | 52.9x | 7.87 | no | | |
| closure | 2000 | 393.2 | 28.6 | 13.8x | 10/10 | 12.5 | 31.4x | 5.72 | no | | |
| generator | 2000 | 334.1 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4102 ns, PHP 11 ns.
