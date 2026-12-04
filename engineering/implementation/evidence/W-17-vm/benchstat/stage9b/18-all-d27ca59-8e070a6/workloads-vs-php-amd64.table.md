| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.7 | 11.6 | 3.1x | 10/10 | 6.2 | 5.8x | 2.33 | no | 3.45 | 14.26 |
| float | 2000 | 43.7 | 10.2 | 4.3x | 10/10 | 1.0 | 42.0x | 2.04 | no | 1.04 | 7.00 |
| concat | 2000 | 488.7 | 68.1 | 7.2x | 10/10 | 46.8 | 10.4x | 13.62 | no | | |
| array_rw | 2000 | 146.4 | 16.9 | 8.7x | 10/10 | 5.8 | 25.4x | 3.38 | no | | |
| array_assoc | 2000 | 240.5 | 29.5 | 8.2x | 10/10 | 8.3 | 28.8x | 5.89 | no | | |
| array_foreach | 2000 | 133.2 | 13.3 | 10.0x | 10/10 | 4.1 | 32.4x | 2.67 | no | | |
| call | 2000 | 128.5 | 11.5 | 11.2x | 10/10 | 3.4 | 37.8x | 2.29 | no | 1.40 | |
| recursion | 5167 | 102.4 | 9.9 | 10.4x | 10/10 | 3.3 | 31.2x | 1.97 | no | 1.19 | 5.92 |
| method | 2000 | 341.1 | 24.5 | 13.9x | 10/10 | 5.3 | 64.3x | 4.90 | no | | |
| closure | 2000 | 240.4 | 18.9 | 12.7x | 10/10 | 7.0 | 34.1x | 3.79 | no | | |
| generator | 2000 | 204.6 | 23.6 | 8.7x | 10/10 | 18.2 | 11.2x | 4.72 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2336 ns, PHP 6 ns.
