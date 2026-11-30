| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.2 | 11.6 | 3.0x | 10/10 | 5.9 | 5.9x | 2.31 | no | 3.44 | 14.16 |
| float | 2000 | 41.6 | 10.1 | 4.1x | 10/10 | 1.0 | 40.2x | 2.03 | no | 1.03 | 7.23 |
| concat | 2000 | 920.3 | 67.8 | 13.6x | 10/10 | 46.5 | 19.8x | 13.56 | no | | |
| array_rw | 2000 | 174.7 | 16.9 | 10.4x | 10/10 | 5.7 | 30.4x | 3.37 | no | | |
| array_assoc | 2000 | 396.6 | 29.6 | 13.4x | 10/10 | 8.4 | 47.4x | 5.91 | no | | |
| array_foreach | 2000 | 152.3 | 13.5 | 11.3x | 10/10 | 4.2 | 36.6x | 2.69 | no | | |
| call | 2000 | 147.7 | 11.3 | 13.1x | 10/10 | 3.4 | 43.7x | 2.26 | no | 1.43 | |
| recursion | 5167 | 128.5 | 9.8 | 13.1x | 10/10 | 3.3 | 39.3x | 1.97 | no | 1.19 | 5.92 |
| method | 2000 | 439.9 | 24.3 | 18.1x | 10/10 | 5.3 | 83.2x | 4.86 | no | | |
| closure | 2000 | 259.2 | 18.8 | 13.8x | 10/10 | 7.1 | 36.4x | 3.77 | no | | |
| generator | 2000 | 192.2 | 23.5 | 8.2x | 10/10 | 18.3 | 10.5x | 4.69 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2362 ns, PHP 6 ns.
