| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 36.8 | 11.6 | 3.2x | 10/10 | 6.0 | 6.1x | 2.31 | no | 3.44 | 14.14 |
| float | 2000 | 40.4 | 10.1 | 4.0x | 10/10 | 1.0 | 39.0x | 2.03 | no | 1.03 | 6.94 |
| concat | 2000 | 479.4 | 68.1 | 7.0x | 10/10 | 46.5 | 10.3x | 13.62 | no | | |
| array_rw | 2000 | 148.3 | 16.8 | 8.8x | 10/10 | 5.7 | 25.8x | 3.36 | no | | |
| array_assoc | 2000 | 242.9 | 29.5 | 8.2x | 10/10 | 8.4 | 29.1x | 5.90 | no | | |
| array_foreach | 2000 | 140.5 | 13.5 | 10.4x | 10/10 | 4.1 | 33.9x | 2.69 | no | | |
| call | 2000 | 45.9 | 11.3 | 4.1x | 10/10 | 3.4 | 13.6x | 2.26 | no | 1.39 | |
| recursion | 5167 | 28.7 | 9.8 | 2.9x | 10/10 | 3.3 | 8.8x | 1.97 | no | 1.18 | 5.87 |
| method | 2000 | 113.5 | 24.3 | 4.7x | 10/10 | 5.3 | 21.4x | 4.86 | no | | |
| closure | 2000 | 56.9 | 18.9 | 3.0x | 10/10 | 7.1 | 8.0x | 3.77 | no | | |
| generator | 2000 | 192.6 | 23.5 | 8.2x | 10/10 | 18.2 | 10.6x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2328 ns, PHP 6 ns.
