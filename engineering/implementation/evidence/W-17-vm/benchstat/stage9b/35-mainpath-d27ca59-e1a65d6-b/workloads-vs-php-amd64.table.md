| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.4 | 11.6 | 3.2x | 10/10 | 6.2 | 6.0x | 2.32 | no | 3.46 | 14.21 |
| float | 2000 | 42.2 | 10.2 | 4.2x | 10/10 | 1.0 | 40.7x | 2.03 | no | 1.03 | 7.26 |
| concat | 2000 | 485.0 | 68.2 | 7.1x | 10/10 | 46.6 | 10.4x | 13.64 | no | | |
| array_rw | 2000 | 146.7 | 16.4 | 8.9x | 10/10 | 5.8 | 25.4x | 3.29 | no | | |
| array_assoc | 2000 | 244.1 | 28.6 | 8.5x | 10/10 | 8.2 | 29.9x | 5.73 | no | | |
| array_foreach | 2000 | 137.2 | 13.1 | 10.4x | 10/10 | 4.0 | 34.2x | 2.63 | no | | |
| call | 2000 | 128.6 | 11.3 | 11.4x | 10/10 | 3.4 | 38.0x | 2.26 | no | 1.43 | |
| recursion | 5167 | 104.4 | 9.9 | 10.6x | 10/10 | 3.3 | 31.8x | 1.97 | no | 1.18 | 5.94 |
| method | 2000 | 347.0 | 24.4 | 14.2x | 10/10 | 5.3 | 65.9x | 4.88 | no | | |
| closure | 2000 | 247.6 | 18.9 | 13.1x | 10/10 | 6.9 | 36.0x | 3.78 | no | | |
| generator | 2000 | 193.3 | 23.5 | 8.2x | 10/10 | 18.0 | 10.7x | 4.71 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2295 ns, PHP 6 ns.
