| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.5 | 11.6 | 3.1x | 10/10 | 6.1 | 6.0x | 2.33 | no | 3.46 | 14.23 |
| float | 2000 | 41.0 | 10.2 | 4.0x | 10/10 | 1.0 | 39.5x | 2.05 | no | 1.04 | 7.28 |
| concat | 2000 | 495.9 | 68.4 | 7.3x | 10/10 | 46.9 | 10.6x | 13.68 | no | | |
| array_rw | 2000 | 153.6 | 16.7 | 9.2x | 10/10 | 5.8 | 26.5x | 3.34 | no | | |
| array_assoc | 2000 | 244.6 | 29.3 | 8.4x | 10/10 | 8.2 | 29.7x | 5.85 | no | | |
| array_foreach | 2000 | 137.5 | 13.3 | 10.3x | 10/10 | 4.1 | 33.4x | 2.66 | no | | |
| call | 2000 | 45.3 | 11.5 | 3.9x | 10/10 | 3.4 | 13.4x | 2.30 | no | 1.44 | |
| recursion | 5167 | 104.8 | 9.9 | 10.6x | 10/10 | 3.3 | 31.9x | 1.97 | no | 1.20 | 5.99 |
| method | 2000 | 349.6 | 24.4 | 14.4x | 10/10 | 5.3 | 66.1x | 4.87 | no | | |
| closure | 2000 | 247.5 | 18.9 | 13.1x | 10/10 | 7.0 | 35.2x | 3.79 | no | | |
| generator | 2000 | 198.5 | 23.5 | 8.4x | 10/10 | 18.2 | 10.9x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2346 ns, PHP 6 ns.
