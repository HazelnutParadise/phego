| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 57.1 | 21.7 | 2.6x | 10/10 | 4.4 | 13.1x | 4.34 | no | 4.92 | 20.44 |
| float | 2000 | 63.0 | 19.2 | 3.3x | 10/10 | 2.2 | 28.9x | 3.84 | no | 2.17 | 9.71 |
| concat | 2000 | 762.0 | 111.5 | 6.8x | 10/10 | 88.9 | 8.6x | 22.30 | no | | |
| array_rw | 2000 | 275.9 | 28.3 | 9.8x | 10/10 | 7.0 | 39.3x | 5.65 | no | | |
| array_assoc | 2000 | 689.7 | 52.1 | 13.2x | 10/10 | 13.2 | 52.2x | 10.42 | no | | |
| array_foreach | 2000 | 244.5 | 23.6 | 10.4x | 10/10 | 6.0 | 41.0x | 4.72 | no | | |
| call | 2000 | 227.2 | 18.9 | 12.0x | 10/10 | 4.7 | 48.4x | 3.79 | no | 2.50 | |
| recursion | 5167 | 162.2 | 15.0 | 10.8x | 10/10 | 6.4 | 25.4x | 3.00 | no | 1.64 | 9.17 |
| method | 2000 | 610.2 | 43.6 | 14.0x | 10/10 | 6.8 | 90.3x | 8.71 | no | | |
| closure | 2000 | 421.5 | 32.4 | 13.0x | 10/10 | 10.9 | 38.6x | 6.48 | no | | |
| generator | 2000 | 324.5 | 40.1 | 8.1x | 10/10 | 28.7 | 11.3x | 8.03 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4292 ns, PHP 10 ns.
