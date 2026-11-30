| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.08 |
| float | 2000 | 46.8 | 13.7 | 3.4x | 10/10 | 1.6 | 28.9x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 1330.5 | 107.0 | 12.4x | 10/10 | 65.6 | 20.3x | 21.39 | no | | |
| array_rw | 2000 | 266.9 | 26.0 | 10.3x | 10/10 | 7.1 | 37.4x | 5.20 | no | | |
| array_assoc | 2000 | 660.1 | 51.6 | 12.8x | 10/10 | 16.8 | 39.3x | 10.32 | no | | |
| array_foreach | 2000 | 241.6 | 21.0 | 11.5x | 10/10 | 7.5 | 32.1x | 4.21 | no | | |
| call | 2000 | 230.2 | 17.8 | 12.9x | 10/10 | 5.9 | 39.1x | 3.56 | no | 1.97 | |
| recursion | 5167 | 197.8 | 15.9 | 12.4x | 10/10 | 7.4 | 26.8x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 692.5 | 39.4 | 17.6x | 10/10 | 10.0 | 69.4x | 7.87 | no | | |
| closure | 2000 | 415.5 | 28.4 | 14.6x | 10/10 | 12.6 | 33.0x | 5.68 | no | | |
| generator | 2000 | 337.9 | 36.5 | 9.3x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4200 ns, PHP 11 ns.
