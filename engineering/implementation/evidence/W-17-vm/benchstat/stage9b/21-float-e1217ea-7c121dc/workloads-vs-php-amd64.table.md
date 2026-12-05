| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 40.1 | 11.6 | 3.4x | 10/10 | 6.3 | 6.4x | 2.32 | no | 3.45 | 14.20 |
| float | 2000 | 42.4 | 10.2 | 4.1x | 10/10 | 1.0 | 40.9x | 2.05 | no | 1.04 | 7.25 |
| concat | 2000 | 482.8 | 68.1 | 7.1x | 10/10 | 46.6 | 10.4x | 13.62 | no | | |
| array_rw | 2000 | 146.5 | 16.5 | 8.9x | 10/10 | 5.7 | 25.5x | 3.29 | no | | |
| array_assoc | 2000 | 234.3 | 28.6 | 8.2x | 10/10 | 8.2 | 28.7x | 5.71 | no | | |
| array_foreach | 2000 | 132.3 | 13.0 | 10.1x | 10/10 | 4.0 | 33.0x | 2.61 | no | | |
| call | 2000 | 120.6 | 11.4 | 10.6x | 10/10 | 3.4 | 35.6x | 2.28 | no | 1.43 | |
| recursion | 5167 | 102.4 | 9.9 | 10.4x | 10/10 | 3.3 | 31.2x | 1.97 | no | 1.19 | 5.96 |
| method | 2000 | 329.9 | 24.4 | 13.5x | 10/10 | 5.3 | 62.7x | 4.89 | no | | |
| closure | 2000 | 237.6 | 18.9 | 12.6x | 10/10 | 6.9 | 34.6x | 3.78 | no | | |
| generator | 2000 | 193.1 | 23.5 | 8.2x | 10/10 | 18.0 | 10.7x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2274 ns, PHP 6 ns.
