| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.4 | 11.6 | 3.3x | 10/10 | 5.8 | 6.6x | 2.32 | no | 3.44 | 14.17 |
| float | 2000 | 45.1 | 10.1 | 4.5x | 10/10 | 1.0 | 43.6x | 2.02 | no | 1.03 | 6.94 |
| concat | 2000 | 482.2 | 68.0 | 7.1x | 10/10 | 46.5 | 10.4x | 13.60 | no | | |
| array_rw | 2000 | 149.5 | 16.3 | 9.2x | 10/10 | 5.7 | 26.1x | 3.26 | no | | |
| array_assoc | 2000 | 242.5 | 28.5 | 8.5x | 10/10 | 8.1 | 29.8x | 5.70 | no | | |
| array_foreach | 2000 | 135.8 | 13.0 | 10.4x | 10/10 | 4.0 | 34.0x | 2.60 | no | | |
| call | 2000 | 122.5 | 11.3 | 10.9x | 10/10 | 3.4 | 36.3x | 2.25 | no | 1.39 | |
| recursion | 5167 | 104.5 | 9.8 | 10.6x | 10/10 | 3.3 | 31.9x | 1.96 | no | 1.15 | 5.87 |
| method | 2000 | 329.3 | 24.3 | 13.5x | 10/10 | 5.2 | 62.8x | 4.87 | no | | |
| closure | 2000 | 237.4 | 18.8 | 12.6x | 10/10 | 6.9 | 34.6x | 3.76 | no | | |
| generator | 2000 | 196.4 | 23.5 | 8.4x | 10/10 | 17.9 | 10.9x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2284 ns, PHP 6 ns.
