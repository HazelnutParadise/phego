| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.1 | 11.6 | 3.4x | 10/10 | 5.9 | 6.6x | 2.32 | no | 3.46 | 14.21 |
| float | 2000 | 45.5 | 10.2 | 4.5x | 10/10 | 1.0 | 43.7x | 2.03 | no | 1.04 | 6.98 |
| concat | 2000 | 490.6 | 68.2 | 7.2x | 10/10 | 46.9 | 10.5x | 13.64 | no | | |
| array_rw | 2000 | 151.7 | 16.6 | 9.1x | 10/10 | 5.8 | 26.3x | 3.32 | no | | |
| array_assoc | 2000 | 246.1 | 28.7 | 8.6x | 10/10 | 8.2 | 30.1x | 5.74 | no | | |
| array_foreach | 2000 | 137.5 | 13.1 | 10.5x | 10/10 | 4.0 | 34.3x | 2.62 | no | | |
| call | 2000 | 131.2 | 11.3 | 11.6x | 10/10 | 3.4 | 38.6x | 2.27 | no | 1.39 | |
| recursion | 5167 | 103.7 | 9.9 | 10.5x | 10/10 | 3.3 | 31.6x | 1.98 | no | 1.18 | 5.90 |
| method | 2000 | 351.3 | 24.5 | 14.4x | 10/10 | 5.3 | 66.7x | 4.89 | no | | |
| closure | 2000 | 250.9 | 19.0 | 13.2x | 10/10 | 6.9 | 36.3x | 3.79 | no | | |
| generator | 2000 | 200.0 | 23.6 | 8.5x | 10/10 | 18.1 | 11.0x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2338 ns, PHP 6 ns.
