| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.3 | 11.7 | 3.3x | 10/10 | 6.2 | 6.2x | 2.34 | no | 3.47 | 14.28 |
| float | 2000 | 40.2 | 10.2 | 3.9x | 10/10 | 1.0 | 38.5x | 2.05 | no | 1.04 | 7.03 |
| concat | 2000 | 489.0 | 68.7 | 7.1x | 10/10 | 46.8 | 10.4x | 13.73 | no | | |
| array_rw | 2000 | 149.4 | 16.7 | 9.0x | 10/10 | 5.8 | 25.8x | 3.33 | no | | |
| array_assoc | 2000 | 245.0 | 29.2 | 8.4x | 10/10 | 8.2 | 29.7x | 5.83 | no | | |
| array_foreach | 2000 | 137.4 | 13.2 | 10.4x | 10/10 | 4.1 | 33.8x | 2.65 | no | | |
| call | 2000 | 53.9 | 11.4 | 4.7x | 10/10 | 3.4 | 15.8x | 2.28 | no | 1.40 | |
| recursion | 5167 | 105.7 | 9.9 | 10.7x | 10/10 | 3.3 | 32.0x | 1.98 | no | 1.19 | 5.92 |
| method | 2000 | 351.0 | 24.5 | 14.3x | 10/10 | 5.3 | 66.1x | 4.91 | no | | |
| closure | 2000 | 243.6 | 19.0 | 12.8x | 10/10 | 7.0 | 34.9x | 3.81 | no | | |
| generator | 2000 | 199.8 | 23.6 | 8.4x | 10/10 | 18.3 | 10.9x | 4.73 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2384 ns, PHP 6 ns.
