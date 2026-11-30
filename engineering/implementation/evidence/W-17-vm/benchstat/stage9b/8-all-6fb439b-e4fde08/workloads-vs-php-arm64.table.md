| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.6 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 12.86 |
| float | 2000 | 47.5 | 13.7 | 3.5x | 10/10 | 1.6 | 29.3x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 1302.4 | 107.0 | 12.2x | 10/10 | 65.6 | 19.9x | 21.39 | no | | |
| array_rw | 2000 | 273.3 | 25.8 | 10.6x | 10/10 | 7.1 | 38.2x | 5.16 | no | | |
| array_assoc | 2000 | 685.0 | 51.7 | 13.3x | 10/10 | 16.8 | 40.9x | 10.33 | no | | |
| array_foreach | 2000 | 228.7 | 21.0 | 10.9x | 10/10 | 7.6 | 30.1x | 4.21 | no | | |
| call | 2000 | 234.1 | 17.8 | 13.2x | 10/10 | 5.9 | 39.8x | 3.56 | no | 1.97 | |
| recursion | 5167 | 199.9 | 15.9 | 12.6x | 10/10 | 7.4 | 27.0x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 717.7 | 39.5 | 18.2x | 10/10 | 10.0 | 71.9x | 7.90 | no | | |
| closure | 2000 | 429.3 | 28.4 | 15.1x | 10/10 | 12.5 | 34.3x | 5.68 | no | | |
| generator | 2000 | 334.0 | 36.7 | 9.1x | 10/10 | 30.6 | 10.9x | 7.34 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4122 ns, PHP 11 ns.
