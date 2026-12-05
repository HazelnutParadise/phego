| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 65.1 | 21.6 | 3.0x | 10/10 | 4.4 | 14.9x | 4.32 | no | 4.97 | 15.94 |
| float | 2000 | 60.6 | 19.4 | 3.1x | 10/10 | 2.2 | 27.8x | 3.88 | no | 2.17 | 7.95 |
| concat | 2000 | 765.4 | 112.2 | 6.8x | 10/10 | 89.0 | 8.6x | 22.43 | no | | |
| array_rw | 2000 | 219.2 | 28.5 | 7.7x | 10/10 | 7.0 | 31.3x | 5.71 | no | | |
| array_assoc | 2000 | 391.3 | 52.4 | 7.5x | 10/10 | 13.2 | 29.6x | 10.48 | no | | |
| array_foreach | 2000 | 209.1 | 23.6 | 8.9x | 10/10 | 6.0 | 34.9x | 4.73 | no | | |
| call | 2000 | 214.8 | 18.9 | 11.3x | 10/10 | 4.7 | 45.8x | 3.79 | no | 2.19 | |
| recursion | 5167 | 160.4 | 14.9 | 10.7x | 10/10 | 6.3 | 25.3x | 2.99 | no | 1.80 | 8.48 |
| method | 2000 | 599.1 | 42.3 | 14.2x | 10/10 | 6.8 | 88.3x | 8.46 | no | | |
| closure | 2000 | 441.3 | 32.1 | 13.7x | 10/10 | 10.9 | 40.4x | 6.43 | no | | |
| generator | 2000 | 342.2 | 40.6 | 8.4x | 10/10 | 28.8 | 11.9x | 8.12 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4055 ns, PHP 10 ns.
