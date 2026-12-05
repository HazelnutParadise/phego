| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.5 | 11.7 | 3.1x | 10/10 | 6.0 | 6.1x | 2.33 | no | 3.47 | 14.28 |
| float | 2000 | 41.4 | 10.2 | 4.1x | 10/10 | 1.0 | 39.6x | 2.04 | no | 1.04 | 7.28 |
| concat | 2000 | 497.8 | 68.2 | 7.3x | 10/10 | 47.0 | 10.6x | 13.64 | no | | |
| array_rw | 2000 | 152.0 | 16.9 | 9.0x | 10/10 | 5.8 | 26.3x | 3.38 | no | | |
| array_assoc | 2000 | 245.9 | 29.3 | 8.4x | 10/10 | 8.3 | 29.5x | 5.86 | no | | |
| array_foreach | 2000 | 138.2 | 13.2 | 10.4x | 10/10 | 4.1 | 33.9x | 2.65 | no | | |
| call | 2000 | 45.4 | 11.4 | 4.0x | 10/10 | 3.4 | 13.3x | 2.29 | no | 1.44 | |
| recursion | 5167 | 105.2 | 9.9 | 10.6x | 10/10 | 3.3 | 32.0x | 1.98 | no | 1.20 | 5.99 |
| method | 2000 | 350.6 | 24.5 | 14.3x | 10/10 | 5.3 | 66.2x | 4.90 | no | | |
| closure | 2000 | 248.5 | 19.0 | 13.1x | 10/10 | 7.0 | 35.5x | 3.80 | no | | |
| generator | 2000 | 199.2 | 23.6 | 8.5x | 10/10 | 18.2 | 10.9x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2387 ns, PHP 6 ns.
