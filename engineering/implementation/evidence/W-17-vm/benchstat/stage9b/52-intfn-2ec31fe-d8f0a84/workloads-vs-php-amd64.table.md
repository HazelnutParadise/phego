| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.1 | 11.6 | 3.3x | 10/10 | 6.0 | 6.3x | 2.32 | no | 3.45 | 14.16 |
| float | 2000 | 41.5 | 10.2 | 4.1x | 10/10 | 1.0 | 40.0x | 2.03 | no | 1.03 | 7.24 |
| concat | 2000 | 481.2 | 68.0 | 7.1x | 10/10 | 46.5 | 10.3x | 13.60 | no | | |
| array_rw | 2000 | 151.2 | 16.8 | 9.0x | 10/10 | 5.7 | 26.3x | 3.35 | no | | |
| array_assoc | 2000 | 242.5 | 29.6 | 8.2x | 10/10 | 8.4 | 28.9x | 5.91 | no | | |
| array_foreach | 2000 | 141.3 | 13.4 | 10.6x | 10/10 | 4.1 | 34.2x | 2.68 | no | | |
| call | 2000 | 45.5 | 11.3 | 4.0x | 10/10 | 3.4 | 13.5x | 2.26 | no | 1.43 | |
| recursion | 5167 | 57.0 | 9.8 | 5.8x | 10/10 | 3.3 | 17.4x | 1.97 | no | 1.19 | 5.94 |
| method | 2000 | 345.9 | 24.3 | 14.2x | 10/10 | 5.3 | 65.2x | 4.86 | no | | |
| closure | 2000 | 246.1 | 18.8 | 13.1x | 10/10 | 7.1 | 34.7x | 3.77 | no | | |
| generator | 2000 | 187.7 | 23.5 | 8.0x | 10/10 | 18.2 | 10.3x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2997 ns, PHP 6 ns.
