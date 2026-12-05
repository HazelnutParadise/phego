| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.7 | 11.6 | 3.3x | 10/10 | 6.3 | 6.2x | 2.32 | no | 3.44 | 14.14 |
| float | 2000 | 39.9 | 10.2 | 3.9x | 10/10 | 1.0 | 38.5x | 2.03 | no | 1.03 | 7.17 |
| concat | 2000 | 489.5 | 67.8 | 7.2x | 10/10 | 46.3 | 10.6x | 13.55 | no | | |
| array_rw | 2000 | 147.2 | 16.3 | 9.0x | 10/10 | 5.7 | 25.6x | 3.27 | no | | |
| array_assoc | 2000 | 242.4 | 28.5 | 8.5x | 10/10 | 8.1 | 29.8x | 5.70 | no | | |
| array_foreach | 2000 | 134.0 | 13.0 | 10.3x | 10/10 | 4.0 | 33.5x | 2.61 | no | | |
| call | 2000 | 119.2 | 11.2 | 10.6x | 10/10 | 3.4 | 35.3x | 2.25 | no | 1.39 | |
| recursion | 5167 | 102.0 | 9.8 | 10.4x | 10/10 | 3.3 | 31.2x | 1.97 | no | 1.18 | 5.88 |
| method | 2000 | 325.3 | 24.3 | 13.4x | 10/10 | 5.2 | 62.0x | 4.86 | no | | |
| closure | 2000 | 236.9 | 18.8 | 12.6x | 10/10 | 6.9 | 34.6x | 3.76 | no | | |
| generator | 2000 | 194.5 | 23.4 | 8.3x | 10/10 | 18.0 | 10.8x | 4.69 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2248 ns, PHP 6 ns.
