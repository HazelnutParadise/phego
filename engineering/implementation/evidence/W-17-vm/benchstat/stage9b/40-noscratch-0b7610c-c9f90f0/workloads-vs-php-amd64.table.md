| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.2 | 11.6 | 3.3x | 10/10 | 5.9 | 6.4x | 2.32 | no | 3.45 | 14.20 |
| float | 2000 | 40.0 | 10.2 | 3.9x | 10/10 | 1.0 | 38.5x | 2.03 | no | 1.03 | 7.25 |
| concat | 2000 | 483.3 | 68.0 | 7.1x | 10/10 | 46.6 | 10.4x | 13.60 | no | | |
| array_rw | 2000 | 150.6 | 16.4 | 9.2x | 10/10 | 5.7 | 26.2x | 3.28 | no | | |
| array_assoc | 2000 | 244.6 | 28.6 | 8.6x | 10/10 | 8.2 | 29.9x | 5.72 | no | | |
| array_foreach | 2000 | 133.2 | 13.0 | 10.2x | 10/10 | 4.0 | 33.2x | 2.61 | no | | |
| call | 2000 | 45.5 | 11.3 | 4.0x | 10/10 | 3.4 | 13.4x | 2.26 | no | 1.43 | |
| recursion | 5167 | 105.7 | 9.9 | 10.7x | 10/10 | 3.3 | 32.3x | 1.97 | no | 1.18 | 5.94 |
| method | 2000 | 332.7 | 24.4 | 13.6x | 10/10 | 5.3 | 63.3x | 4.88 | no | | |
| closure | 2000 | 235.3 | 18.9 | 12.5x | 10/10 | 6.9 | 34.2x | 3.78 | no | | |
| generator | 2000 | 197.1 | 23.5 | 8.4x | 10/10 | 18.0 | 10.9x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2298 ns, PHP 6 ns.
