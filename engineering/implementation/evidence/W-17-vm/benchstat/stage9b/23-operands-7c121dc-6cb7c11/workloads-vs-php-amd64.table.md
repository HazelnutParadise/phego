| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 41.0 | 11.6 | 3.5x | 10/10 | 6.3 | 6.5x | 2.32 | no | 3.45 | 14.15 |
| float | 2000 | 46.3 | 10.1 | 4.6x | 10/10 | 1.0 | 44.6x | 2.03 | no | 1.03 | 6.96 |
| concat | 2000 | 489.5 | 67.9 | 7.2x | 10/10 | 46.6 | 10.5x | 13.59 | no | | |
| array_rw | 2000 | 148.8 | 16.4 | 9.1x | 10/10 | 5.7 | 26.0x | 3.27 | no | | |
| array_assoc | 2000 | 232.2 | 28.6 | 8.1x | 10/10 | 8.2 | 28.5x | 5.71 | no | | |
| array_foreach | 2000 | 133.2 | 13.1 | 10.2x | 10/10 | 4.0 | 33.3x | 2.62 | no | | |
| call | 2000 | 131.7 | 11.4 | 11.6x | 10/10 | 3.4 | 38.9x | 2.27 | no | 1.39 | |
| recursion | 5167 | 103.3 | 9.9 | 10.5x | 10/10 | 3.3 | 31.5x | 1.97 | no | 1.15 | 5.89 |
| method | 2000 | 344.8 | 24.4 | 14.1x | 10/10 | 5.3 | 65.6x | 4.88 | no | | |
| closure | 2000 | 244.4 | 18.9 | 12.9x | 10/10 | 6.9 | 35.5x | 3.78 | no | | |
| generator | 2000 | 198.4 | 23.5 | 8.4x | 10/10 | 18.0 | 11.0x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2300 ns, PHP 6 ns.
