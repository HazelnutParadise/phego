| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 50.1 | 16.1 | 3.1x | 10/10 | 7.6 | 6.6x | 3.22 | no | 4.41 | 18.73 |
| float | 2000 | 50.8 | 13.7 | 3.7x | 10/10 | 2.4 | 21.5x | 2.74 | no | 2.32 | 9.31 |
| concat | 2000 | 678.9 | 96.2 | 7.1x | 10/10 | 67.8 | 10.0x | 19.25 | no | | |
| array_rw | 2000 | 210.8 | 25.5 | 8.3x | 10/10 | 7.5 | 27.9x | 5.09 | no | | |
| array_assoc | 2000 | 328.6 | 46.1 | 7.1x | 10/10 | 13.6 | 24.2x | 9.22 | no | | |
| array_foreach | 2000 | 195.4 | 19.5 | 10.0x | 10/10 | 6.0 | 32.8x | 3.89 | no | | |
| call | 2000 | 69.7 | 15.0 | 4.6x | 10/10 | 4.7 | 14.8x | 3.01 | no | 2.03 | |
| recursion | 5167 | 41.1 | 14.1 | 2.9x | 10/10 | 5.5 | 7.5x | 2.82 | no | 1.70 | 8.17 |
| method | 2000 | 171.0 | 38.2 | 4.5x | 10/10 | 8.0 | 21.3x | 7.64 | no | | |
| closure | 2000 | 86.3 | 25.8 | 3.3x | 10/10 | 10.3 | 8.3x | 5.16 | no | | |
| generator | 2000 | 302.1 | 32.4 | 9.3x | 10/10 | 26.0 | 11.6x | 6.48 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3768 ns, PHP 12 ns.
