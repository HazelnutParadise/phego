| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 62.6 | 21.6 | 2.9x | 10/10 | 4.4 | 14.4x | 4.32 | no | 4.92 | 20.45 |
| float | 2000 | 57.4 | 19.2 | 3.0x | 10/10 | 2.2 | 26.3x | 3.85 | no | 2.17 | 9.71 |
| concat | 2000 | 768.0 | 111.3 | 6.9x | 10/10 | 87.5 | 8.8x | 22.27 | no | | |
| array_rw | 2000 | 227.8 | 28.7 | 7.9x | 10/10 | 7.0 | 32.6x | 5.73 | no | | |
| array_assoc | 2000 | 384.6 | 52.5 | 7.3x | 10/10 | 13.4 | 28.7x | 10.50 | no | | |
| array_foreach | 2000 | 201.7 | 23.6 | 8.5x | 10/10 | 6.0 | 33.7x | 4.72 | no | | |
| call | 2000 | 75.6 | 19.4 | 3.9x | 10/10 | 4.7 | 16.1x | 3.87 | no | 2.50 | |
| recursion | 5167 | 173.4 | 15.0 | 11.6x | 10/10 | 6.4 | 27.1x | 2.99 | no | 1.64 | 9.12 |
| method | 2000 | 619.0 | 44.0 | 14.1x | 10/10 | 6.8 | 91.0x | 8.80 | no | | |
| closure | 2000 | 436.5 | 32.3 | 13.5x | 10/10 | 10.9 | 39.9x | 6.46 | no | | |
| generator | 2000 | 345.5 | 40.8 | 8.5x | 10/10 | 28.9 | 12.0x | 8.16 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4170 ns, PHP 10 ns.
