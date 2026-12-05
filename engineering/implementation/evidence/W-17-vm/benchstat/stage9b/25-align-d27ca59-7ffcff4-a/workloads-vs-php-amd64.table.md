| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.3 | 11.7 | 3.4x | 10/10 | 6.3 | 6.2x | 2.34 | no | 3.47 | 14.30 |
| float | 2000 | 45.4 | 10.2 | 4.5x | 10/10 | 1.0 | 43.6x | 2.04 | no | 1.04 | 7.30 |
| concat | 2000 | 487.8 | 68.6 | 7.1x | 10/10 | 46.8 | 10.4x | 13.71 | no | | |
| array_rw | 2000 | 154.1 | 16.7 | 9.2x | 10/10 | 5.8 | 26.8x | 3.33 | no | | |
| array_assoc | 2000 | 244.9 | 28.9 | 8.5x | 10/10 | 8.3 | 29.7x | 5.79 | no | | |
| array_foreach | 2000 | 138.7 | 13.2 | 10.5x | 10/10 | 4.0 | 34.3x | 2.63 | no | | |
| call | 2000 | 125.0 | 11.4 | 11.0x | 10/10 | 3.4 | 36.8x | 2.28 | no | 1.44 | |
| recursion | 5167 | 102.7 | 9.9 | 10.4x | 10/10 | 3.3 | 31.2x | 1.98 | no | 1.20 | 5.98 |
| method | 2000 | 339.9 | 24.5 | 13.9x | 10/10 | 5.3 | 64.2x | 4.90 | no | | |
| closure | 2000 | 240.7 | 18.9 | 12.7x | 10/10 | 7.0 | 34.6x | 3.79 | no | | |
| generator | 2000 | 194.9 | 23.6 | 8.2x | 10/10 | 18.3 | 10.7x | 4.73 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2364 ns, PHP 6 ns.
