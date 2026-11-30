| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 51.1 | 11.6 | 4.4x | 10/10 | 6.3 | 8.1x | 2.33 | no | 3.46 | 14.18 |
| float | 2000 | 48.6 | 10.2 | 4.8x | 10/10 | 1.0 | 46.8x | 2.04 | no | 1.03 | 7.26 |
| concat | 2000 | 931.3 | 68.2 | 13.7x | 10/10 | 46.6 | 20.0x | 13.64 | no | | |
| array_rw | 2000 | 382.5 | 16.4 | 23.4x | 10/10 | 5.7 | 66.6x | 3.27 | no | | |
| array_assoc | 2000 | 528.8 | 28.6 | 18.5x | 10/10 | 8.2 | 64.8x | 5.72 | no | | |
| array_foreach | 2000 | 249.0 | 13.0 | 19.1x | 10/10 | 4.0 | 62.3x | 2.61 | no | | |
| call | 2000 | 175.9 | 11.3 | 15.6x | 10/10 | 3.4 | 52.0x | 2.26 | no | 1.43 | |
| recursion | 5167 | 144.8 | 9.8 | 14.7x | 10/10 | 3.3 | 44.1x | 1.97 | no | 1.17 | 5.94 |
| method | 2000 | 426.4 | 24.4 | 17.5x | 10/10 | 5.3 | 81.1x | 4.88 | no | | |
| closure | 2000 | 261.3 | 18.9 | 13.8x | 10/10 | 6.9 | 37.9x | 3.78 | no | | |
| generator | 2000 | 203.2 | 23.5 | 8.6x | 10/10 | 18.0 | 11.3x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2370 ns, PHP 6 ns.
