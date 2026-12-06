| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.3 | 11.6 | 3.3x | 10/10 | 5.9 | 6.5x | 2.32 | no | 3.45 | 14.14 |
| float | 2000 | 40.7 | 10.2 | 4.0x | 10/10 | 1.0 | 39.3x | 2.03 | no | 1.03 | 7.23 |
| concat | 2000 | 477.7 | 67.7 | 7.1x | 10/10 | 46.5 | 10.3x | 13.54 | no | | |
| array_rw | 2000 | 148.8 | 16.8 | 8.9x | 10/10 | 5.7 | 26.0x | 3.36 | no | | |
| array_assoc | 2000 | 250.6 | 29.5 | 8.5x | 10/10 | 8.4 | 29.9x | 5.90 | no | | |
| array_foreach | 2000 | 139.8 | 13.5 | 10.4x | 10/10 | 4.1 | 33.8x | 2.70 | no | | |
| call | 2000 | 45.9 | 11.3 | 4.1x | 10/10 | 3.4 | 13.6x | 2.26 | no | 1.43 | |
| recursion | 5167 | 28.9 | 9.8 | 2.9x | 10/10 | 3.3 | 8.8x | 1.97 | no | 1.17 | 5.92 |
| method | 2000 | 113.6 | 24.4 | 4.7x | 10/10 | 5.3 | 21.5x | 4.88 | no | | |
| closure | 2000 | 57.0 | 18.8 | 3.0x | 10/10 | 7.1 | 8.0x | 3.77 | no | | |
| generator | 2000 | 188.3 | 23.4 | 8.0x | 10/10 | 18.2 | 10.3x | 4.68 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2345 ns, PHP 6 ns.
