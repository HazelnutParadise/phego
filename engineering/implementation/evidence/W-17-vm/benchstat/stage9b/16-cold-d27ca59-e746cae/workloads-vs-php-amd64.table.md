| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.3 | 11.7 | 3.2x | 10/10 | 6.3 | 5.9x | 2.34 | no | 3.47 | 14.21 |
| float | 2000 | 41.4 | 10.2 | 4.1x | 10/10 | 1.0 | 39.6x | 2.04 | no | 1.04 | 7.28 |
| concat | 2000 | 482.9 | 68.5 | 7.1x | 10/10 | 46.9 | 10.3x | 13.69 | no | | |
| array_rw | 2000 | 176.4 | 16.7 | 10.6x | 10/10 | 5.8 | 30.5x | 3.33 | no | | |
| array_assoc | 2000 | 391.0 | 28.9 | 13.5x | 10/10 | 8.3 | 47.2x | 5.78 | no | | |
| array_foreach | 2000 | 148.3 | 13.2 | 11.2x | 10/10 | 4.1 | 36.6x | 2.65 | no | | |
| call | 2000 | 122.6 | 11.4 | 10.8x | 10/10 | 3.4 | 36.0x | 2.28 | no | 1.44 | |
| recursion | 5167 | 103.9 | 9.9 | 10.5x | 10/10 | 3.3 | 31.5x | 1.98 | no | 1.18 | 5.97 |
| method | 2000 | 334.5 | 24.5 | 13.7x | 10/10 | 5.3 | 63.3x | 4.90 | no | | |
| closure | 2000 | 243.1 | 19.0 | 12.8x | 10/10 | 7.0 | 34.9x | 3.80 | no | | |
| generator | 2000 | 187.2 | 23.6 | 7.9x | 10/10 | 18.2 | 10.3x | 4.73 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2372 ns, PHP 6 ns.
