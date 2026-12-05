| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.9 | 11.6 | 3.4x | 10/10 | 6.0 | 6.4x | 2.32 | no | 3.44 | 14.14 |
| float | 2000 | 45.2 | 10.1 | 4.5x | 10/10 | 1.0 | 43.7x | 2.03 | no | 1.03 | 6.96 |
| concat | 2000 | 482.1 | 68.0 | 7.1x | 10/10 | 46.7 | 10.3x | 13.61 | no | | |
| array_rw | 2000 | 151.0 | 16.4 | 9.2x | 10/10 | 5.7 | 26.4x | 3.29 | no | | |
| array_assoc | 2000 | 248.1 | 28.6 | 8.7x | 10/10 | 8.2 | 30.4x | 5.72 | no | | |
| array_foreach | 2000 | 137.3 | 13.0 | 10.5x | 10/10 | 4.0 | 34.3x | 2.61 | no | | |
| call | 2000 | 128.4 | 11.3 | 11.4x | 10/10 | 3.4 | 38.0x | 2.26 | no | 1.39 | |
| recursion | 5167 | 102.3 | 9.8 | 10.4x | 10/10 | 3.3 | 31.3x | 1.97 | no | 1.18 | 5.88 |
| method | 2000 | 346.5 | 24.3 | 14.2x | 10/10 | 5.2 | 66.0x | 4.87 | no | | |
| closure | 2000 | 244.6 | 18.9 | 12.9x | 10/10 | 6.9 | 35.7x | 3.78 | no | | |
| generator | 2000 | 203.0 | 23.5 | 8.6x | 10/10 | 18.0 | 11.3x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2320 ns, PHP 6 ns.
