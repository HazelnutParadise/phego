| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.6 | 11.6 | 3.1x | 10/10 | 6.1 | 5.8x | 2.33 | no | 3.45 | 14.18 |
| float | 2000 | 43.6 | 10.2 | 4.3x | 10/10 | 1.0 | 42.1x | 2.04 | no | 1.03 | 7.25 |
| concat | 2000 | 484.1 | 67.9 | 7.1x | 10/10 | 46.5 | 10.4x | 13.59 | no | | |
| array_rw | 2000 | 182.3 | 16.4 | 11.1x | 10/10 | 5.7 | 31.7x | 3.28 | no | | |
| array_assoc | 2000 | 397.9 | 28.6 | 13.9x | 10/10 | 8.2 | 48.8x | 5.71 | no | | |
| array_foreach | 2000 | 151.8 | 13.0 | 11.6x | 10/10 | 4.0 | 38.0x | 2.61 | no | | |
| call | 2000 | 129.0 | 11.4 | 11.3x | 10/10 | 3.4 | 38.1x | 2.28 | no | 1.43 | |
| recursion | 5167 | 105.6 | 9.9 | 10.7x | 10/10 | 3.3 | 32.3x | 1.97 | no | 1.17 | 5.94 |
| method | 2000 | 346.5 | 24.3 | 14.2x | 10/10 | 5.3 | 66.0x | 4.87 | no | | |
| closure | 2000 | 245.5 | 18.9 | 13.0x | 10/10 | 6.9 | 35.7x | 3.78 | no | | |
| generator | 2000 | 194.4 | 23.6 | 8.3x | 10/10 | 18.0 | 10.8x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2374 ns, PHP 6 ns.
