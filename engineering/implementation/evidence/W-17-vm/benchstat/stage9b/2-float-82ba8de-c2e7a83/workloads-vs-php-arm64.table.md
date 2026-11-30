| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 104.4 | 16.6 | 6.3x | 10/10 | 4.1 | 25.6x | 3.31 | no | 3.75 | 15.12 |
| float | 2000 | 88.2 | 13.7 | 6.4x | 10/10 | 1.6 | 54.4x | 2.74 | no | 1.92 | 8.28 |
| concat | 2000 | 1324.4 | 107.1 | 12.4x | 10/10 | 65.6 | 20.2x | 21.42 | no | | |
| array_rw | 2000 | 681.3 | 25.7 | 26.5x | 10/10 | 7.2 | 95.1x | 5.14 | no | | |
| array_assoc | 2000 | 959.9 | 51.7 | 18.6x | 10/10 | 16.8 | 57.1x | 10.34 | no | | |
| array_foreach | 2000 | 399.1 | 21.1 | 18.9x | 10/10 | 7.6 | 52.5x | 4.21 | no | | |
| call | 2000 | 267.1 | 17.8 | 15.0x | 10/10 | 5.9 | 45.4x | 3.57 | no | 1.96 | |
| recursion | 5167 | 200.9 | 15.9 | 12.6x | 10/10 | 7.4 | 27.2x | 3.18 | no | 1.18 | 7.24 |
| method | 2000 | 727.2 | 39.4 | 18.5x | 10/10 | 10.0 | 72.8x | 7.87 | no | | |
| closure | 2000 | 427.2 | 28.4 | 15.0x | 10/10 | 12.5 | 34.1x | 5.68 | no | | |
| generator | 2000 | 338.2 | 36.6 | 9.2x | 10/10 | 30.6 | 11.0x | 7.32 | no | | |

Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4045 ns, PHP 11 ns.
