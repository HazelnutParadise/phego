| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.5 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 12.96 |
| float | 2000 | 42.3 | 13.7 | 3.1x | 10/10 | 1.6 | 26.1x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 789.2 | 106.9 | 7.4x | 10/10 | 65.7 | 12.0x | 21.38 | no | | |
| array_rw | 2000 | 212.8 | 26.0 | 8.2x | 10/10 | 7.1 | 29.8x | 5.20 | no | | |
| array_assoc | 2000 | 349.5 | 51.7 | 6.8x | 10/10 | 16.7 | 20.9x | 10.35 | no | | |
| array_foreach | 2000 | 197.0 | 21.0 | 9.4x | 10/10 | 7.6 | 25.9x | 4.21 | no | | |
| call | 2000 | 66.7 | 17.8 | 3.7x | 10/10 | 5.9 | 11.3x | 3.57 | no | 1.97 | |
| recursion | 5167 | 36.0 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 170.2 | 39.4 | 4.3x | 10/10 | 10.0 | 17.1x | 7.89 | no | | |
| closure | 2000 | 85.3 | 28.5 | 3.0x | 10/10 | 12.4 | 6.9x | 5.69 | no | | |
| generator | 2000 | 338.9 | 36.7 | 9.2x | 10/10 | 30.6 | 11.1x | 7.35 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3971 ns, PHP 11 ns.
