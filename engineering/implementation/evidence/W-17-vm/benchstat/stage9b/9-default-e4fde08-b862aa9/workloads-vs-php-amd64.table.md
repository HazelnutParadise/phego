| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.0 | 11.6 | 3.0x | 10/10 | 6.3 | 5.6x | 2.32 | no | 3.44 | 14.16 |
| float | 2000 | 41.8 | 10.2 | 4.1x | 10/10 | 1.0 | 40.4x | 2.03 | no | 1.03 | 7.23 |
| concat | 2000 | 915.8 | 67.8 | 13.5x | 10/10 | 46.6 | 19.6x | 13.56 | no | | |
| array_rw | 2000 | 173.3 | 16.7 | 10.4x | 10/10 | 5.7 | 30.2x | 3.34 | no | | |
| array_assoc | 2000 | 404.2 | 29.5 | 13.7x | 10/10 | 8.4 | 48.3x | 5.91 | no | | |
| array_foreach | 2000 | 148.1 | 13.4 | 11.0x | 10/10 | 4.1 | 35.8x | 2.69 | no | | |
| call | 2000 | 147.7 | 11.2 | 13.1x | 10/10 | 3.4 | 43.8x | 2.25 | no | 1.43 | |
| recursion | 5167 | 130.5 | 9.8 | 13.3x | 10/10 | 3.3 | 40.0x | 1.96 | no | 1.18 | 5.92 |
| method | 2000 | 431.0 | 24.3 | 17.8x | 10/10 | 5.3 | 81.5x | 4.86 | no | | |
| closure | 2000 | 266.7 | 18.8 | 14.1x | 10/10 | 7.1 | 37.5x | 3.77 | no | | |
| generator | 2000 | 186.3 | 23.4 | 8.0x | 10/10 | 18.2 | 10.3x | 4.68 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2305 ns, PHP 6 ns.
