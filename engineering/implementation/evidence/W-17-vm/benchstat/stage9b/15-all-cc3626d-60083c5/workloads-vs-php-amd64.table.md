| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 49.2 | 16.0 | 3.1x | 10/10 | 7.6 | 6.4x | 3.20 | no | 4.41 | 18.75 |
| float | 2000 | 53.6 | 13.7 | 3.9x | 10/10 | 2.4 | 22.6x | 2.74 | no | 2.32 | 9.27 |
| concat | 2000 | 675.1 | 94.5 | 7.1x | 10/10 | 67.6 | 10.0x | 18.90 | no | | |
| array_rw | 2000 | 254.9 | 25.5 | 10.0x | 10/10 | 7.5 | 33.9x | 5.09 | no | | |
| array_assoc | 2000 | 576.4 | 46.3 | 12.5x | 10/10 | 13.6 | 42.5x | 9.25 | no | | |
| array_foreach | 2000 | 208.6 | 19.4 | 10.7x | 10/10 | 6.0 | 34.9x | 3.89 | no | | |
| call | 2000 | 196.9 | 15.1 | 13.1x | 10/10 | 4.7 | 41.8x | 3.01 | no | 2.03 | |
| recursion | 5167 | 159.7 | 14.1 | 11.3x | 10/10 | 5.5 | 29.0x | 2.83 | no | 1.70 | 8.18 |
| method | 2000 | 536.9 | 38.2 | 14.1x | 10/10 | 8.1 | 66.7x | 7.64 | no | | |
| closure | 2000 | 369.4 | 26.5 | 14.0x | 10/10 | 10.4 | 35.4x | 5.29 | no | | |
| generator | 2000 | 299.4 | 32.5 | 9.2x | 10/10 | 25.5 | 11.7x | 6.51 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3678 ns, PHP 12 ns.
