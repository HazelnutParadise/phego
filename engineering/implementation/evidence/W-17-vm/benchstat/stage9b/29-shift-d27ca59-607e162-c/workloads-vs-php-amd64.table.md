| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.4 | 11.6 | 3.1x | 10/10 | 5.9 | 6.0x | 2.31 | no | 3.44 | 14.13 |
| float | 2000 | 43.4 | 10.2 | 4.3x | 10/10 | 1.0 | 42.0x | 2.03 | no | 1.03 | 7.23 |
| concat | 2000 | 480.9 | 67.7 | 7.1x | 10/10 | 46.5 | 10.3x | 13.55 | no | | |
| array_rw | 2000 | 180.2 | 16.4 | 11.0x | 10/10 | 5.7 | 31.4x | 3.28 | no | | |
| array_assoc | 2000 | 396.7 | 28.6 | 13.8x | 10/10 | 8.1 | 48.9x | 5.73 | no | | |
| array_foreach | 2000 | 150.2 | 13.0 | 11.5x | 10/10 | 4.0 | 37.6x | 2.60 | no | | |
| call | 2000 | 128.4 | 11.3 | 11.4x | 10/10 | 3.4 | 38.0x | 2.26 | no | 1.43 | |
| recursion | 5167 | 105.2 | 9.8 | 10.7x | 10/10 | 3.3 | 32.2x | 1.97 | no | 1.17 | 5.92 |
| method | 2000 | 345.1 | 24.3 | 14.2x | 10/10 | 5.2 | 65.9x | 4.86 | no | | |
| closure | 2000 | 244.6 | 18.9 | 13.0x | 10/10 | 6.9 | 35.6x | 3.77 | no | | |
| generator | 2000 | 193.8 | 23.5 | 8.3x | 10/10 | 18.0 | 10.7x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2304 ns, PHP 6 ns.
