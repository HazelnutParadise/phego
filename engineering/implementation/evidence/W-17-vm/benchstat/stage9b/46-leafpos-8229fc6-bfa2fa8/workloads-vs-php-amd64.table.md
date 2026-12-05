| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.5 | 11.6 | 3.1x | 10/10 | 6.3 | 5.8x | 2.33 | no | 3.46 | 14.22 |
| float | 2000 | 41.2 | 10.2 | 4.0x | 10/10 | 1.0 | 39.6x | 2.04 | no | 1.04 | 7.26 |
| concat | 2000 | 493.9 | 68.4 | 7.2x | 10/10 | 46.8 | 10.6x | 13.68 | no | | |
| array_rw | 2000 | 152.0 | 16.5 | 9.2x | 10/10 | 5.8 | 26.3x | 3.31 | no | | |
| array_assoc | 2000 | 244.8 | 28.8 | 8.5x | 10/10 | 8.2 | 29.9x | 5.76 | no | | |
| array_foreach | 2000 | 136.9 | 13.2 | 10.4x | 10/10 | 4.0 | 33.9x | 2.63 | no | | |
| call | 2000 | 45.2 | 11.3 | 4.0x | 10/10 | 3.4 | 13.3x | 2.27 | no | 1.44 | |
| recursion | 5167 | 105.0 | 9.9 | 10.6x | 10/10 | 3.3 | 31.9x | 1.98 | no | 1.20 | 5.97 |
| method | 2000 | 350.8 | 24.5 | 14.3x | 10/10 | 5.3 | 66.4x | 4.90 | no | | |
| closure | 2000 | 248.4 | 19.0 | 13.1x | 10/10 | 6.9 | 36.0x | 3.80 | no | | |
| generator | 2000 | 198.9 | 23.6 | 8.4x | 10/10 | 18.2 | 11.0x | 4.72 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2330 ns, PHP 6 ns.
