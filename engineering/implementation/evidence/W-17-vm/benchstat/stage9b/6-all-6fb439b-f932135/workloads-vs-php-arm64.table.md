| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 13.11 |
| float | 2000 | 47.4 | 13.7 | 3.5x | 10/10 | 1.6 | 29.3x | 2.73 | no | 1.92 | 6.50 |
| concat | 2000 | 1293.4 | 106.9 | 12.1x | 10/10 | 65.5 | 19.7x | 21.39 | no | | |
| array_rw | 2000 | 263.5 | 26.0 | 10.1x | 10/10 | 7.1 | 36.9x | 5.19 | no | | |
| array_assoc | 2000 | 664.3 | 51.8 | 12.8x | 10/10 | 16.8 | 39.7x | 10.36 | no | | |
| array_foreach | 2000 | 231.8 | 21.0 | 11.0x | 10/10 | 7.5 | 30.7x | 4.21 | no | | |
| call | 2000 | 231.9 | 17.8 | 13.1x | 10/10 | 5.9 | 39.4x | 3.55 | no | 1.97 | |
| recursion | 5167 | 200.2 | 15.9 | 12.6x | 10/10 | 7.4 | 27.1x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 700.2 | 39.4 | 17.8x | 10/10 | 10.0 | 70.2x | 7.88 | no | | |
| closure | 2000 | 417.8 | 28.4 | 14.7x | 10/10 | 12.5 | 33.4x | 5.69 | no | | |
| generator | 2000 | 334.8 | 36.5 | 9.2x | 10/10 | 30.5 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4096 ns, PHP 11 ns.
