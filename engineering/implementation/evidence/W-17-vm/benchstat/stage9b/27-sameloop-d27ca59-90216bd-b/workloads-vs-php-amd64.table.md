| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.0 | 11.7 | 3.3x | 10/10 | 5.8 | 6.7x | 2.33 | no | 3.47 | 14.29 |
| float | 2000 | 45.7 | 10.2 | 4.5x | 10/10 | 1.0 | 43.7x | 2.05 | no | 1.04 | 7.00 |
| concat | 2000 | 486.7 | 68.3 | 7.1x | 10/10 | 46.9 | 10.4x | 13.67 | no | | |
| array_rw | 2000 | 152.5 | 16.7 | 9.1x | 10/10 | 5.8 | 26.4x | 3.35 | no | | |
| array_assoc | 2000 | 249.8 | 28.9 | 8.6x | 10/10 | 8.3 | 30.2x | 5.79 | no | | |
| array_foreach | 2000 | 139.1 | 13.2 | 10.5x | 10/10 | 4.1 | 34.3x | 2.65 | no | | |
| call | 2000 | 129.7 | 11.4 | 11.4x | 10/10 | 3.4 | 38.1x | 2.28 | no | 1.40 | |
| recursion | 5167 | 103.3 | 9.9 | 10.4x | 10/10 | 3.3 | 31.4x | 1.98 | no | 1.19 | 5.92 |
| method | 2000 | 349.6 | 24.5 | 14.3x | 10/10 | 5.3 | 65.9x | 4.90 | no | | |
| closure | 2000 | 246.8 | 19.0 | 13.0x | 10/10 | 7.0 | 35.1x | 3.80 | no | | |
| generator | 2000 | 205.1 | 23.6 | 8.7x | 10/10 | 18.2 | 11.3x | 4.72 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2367 ns, PHP 6 ns.
