| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.8 | 11.6 | 3.2x | 10/10 | 6.1 | 6.0x | 2.31 | no | 3.45 | 14.17 |
| float | 2000 | 40.8 | 10.1 | 4.0x | 10/10 | 1.0 | 39.4x | 2.02 | no | 1.03 | 7.24 |
| concat | 2000 | 932.1 | 67.8 | 13.7x | 10/10 | 46.4 | 20.1x | 13.56 | no | | |
| array_rw | 2000 | 173.8 | 16.3 | 10.6x | 10/10 | 5.7 | 30.2x | 3.27 | no | | |
| array_assoc | 2000 | 395.3 | 28.5 | 13.9x | 10/10 | 8.1 | 48.6x | 5.70 | no | | |
| array_foreach | 2000 | 149.5 | 13.1 | 11.4x | 10/10 | 4.0 | 37.3x | 2.62 | no | | |
| call | 2000 | 120.3 | 11.3 | 10.7x | 10/10 | 3.4 | 35.6x | 2.25 | no | 1.43 | |
| recursion | 5167 | 101.8 | 9.8 | 10.3x | 10/10 | 3.3 | 31.1x | 1.97 | no | 1.18 | 5.92 |
| method | 2000 | 404.1 | 24.3 | 16.6x | 10/10 | 5.3 | 76.7x | 4.87 | no | | |
| closure | 2000 | 229.5 | 18.9 | 12.2x | 10/10 | 6.9 | 33.5x | 3.78 | no | | |
| generator | 2000 | 194.0 | 23.5 | 8.3x | 10/10 | 18.0 | 10.8x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2244 ns, PHP 6 ns.
