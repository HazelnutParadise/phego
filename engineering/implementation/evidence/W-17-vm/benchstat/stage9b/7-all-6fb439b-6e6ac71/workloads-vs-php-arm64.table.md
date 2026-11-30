| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.6x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 15.02 |
| float | 2000 | 47.7 | 13.7 | 3.5x | 10/10 | 1.6 | 29.5x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 1327.3 | 107.0 | 12.4x | 10/10 | 65.6 | 20.2x | 21.40 | no | | |
| array_rw | 2000 | 277.8 | 25.7 | 10.8x | 10/10 | 7.1 | 38.9x | 5.14 | no | | |
| array_assoc | 2000 | 685.8 | 51.8 | 13.2x | 10/10 | 16.7 | 41.0x | 10.36 | no | | |
| array_foreach | 2000 | 229.7 | 21.0 | 10.9x | 10/10 | 7.6 | 30.2x | 4.21 | no | | |
| call | 2000 | 235.7 | 17.8 | 13.3x | 10/10 | 5.9 | 40.0x | 3.56 | no | 1.96 | |
| recursion | 5167 | 202.1 | 15.9 | 12.7x | 10/10 | 7.4 | 27.3x | 3.18 | no | 1.18 | 7.21 |
| method | 2000 | 717.0 | 39.3 | 18.2x | 10/10 | 10.0 | 71.9x | 7.87 | no | | |
| closure | 2000 | 429.0 | 28.5 | 15.0x | 10/10 | 12.5 | 34.3x | 5.70 | no | | |
| generator | 2000 | 334.5 | 36.6 | 9.1x | 10/10 | 30.6 | 10.9x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4214 ns, PHP 11 ns.
