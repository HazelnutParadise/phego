| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 63.7 | 21.4 | 3.0x | 10/10 | 4.4 | 14.6x | 4.28 | no | 4.93 | 20.48 |
| float | 2000 | 59.3 | 19.2 | 3.1x | 10/10 | 2.2 | 27.2x | 3.84 | no | 2.17 | 9.70 |
| concat | 2000 | 806.6 | 111.8 | 7.2x | 10/10 | 89.5 | 9.0x | 22.36 | no | | |
| array_rw | 2000 | 224.0 | 29.4 | 7.6x | 10/10 | 7.1 | 31.6x | 5.88 | no | | |
| array_assoc | 2000 | 385.7 | 52.3 | 7.4x | 10/10 | 13.4 | 28.8x | 10.47 | no | | |
| array_foreach | 2000 | 207.6 | 24.4 | 8.5x | 10/10 | 6.1 | 34.0x | 4.88 | no | | |
| call | 2000 | 77.7 | 19.0 | 4.1x | 10/10 | 4.7 | 16.5x | 3.79 | no | 2.54 | |
| recursion | 5167 | 44.0 | 15.0 | 2.9x | 10/10 | 6.4 | 6.8x | 3.01 | no | 1.64 | 9.22 |
| method | 2000 | 186.8 | 45.1 | 4.1x | 10/10 | 7.0 | 26.8x | 9.01 | no | | |
| closure | 2000 | 95.3 | 33.4 | 2.9x | 10/10 | 11.0 | 8.7x | 6.68 | no | | |
| generator | 2000 | 329.0 | 40.5 | 8.1x | 10/10 | 29.4 | 11.2x | 8.11 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4232 ns, PHP 10 ns.
