| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 46.1 | 17.7 | 2.6x | 10/10 | 3.8 | 12.1x | 3.54 | no | 4.36 | 13.63 |
| float | 2000 | 45.5 | 13.8 | 3.3x | 10/10 | 1.8 | 25.9x | 2.75 | no | 1.75 | 6.89 |
| concat | 2000 | 653.0 | 92.3 | 7.1x | 10/10 | 64.7 | 10.1x | 18.46 | no | | |
| array_rw | 2000 | 210.4 | 21.0 | 10.0x | 10/10 | 5.8 | 36.0x | 4.19 | no | | |
| array_assoc | 2000 | 661.3 | 39.7 | 16.7x | 10/10 | 11.4 | 58.0x | 7.93 | no | | |
| array_foreach | 2000 | 183.8 | 16.9 | 10.9x | 10/10 | 5.1 | 36.2x | 3.37 | no | | |
| call | 2000 | 181.5 | 13.5 | 13.4x | 10/10 | 4.2 | 43.0x | 2.70 | no | 1.92 | |
| recursion | 5167 | 142.4 | 11.9 | 12.0x | 10/10 | 5.6 | 25.4x | 2.38 | no | 1.55 | 6.79 |
| method | 2000 | 569.8 | 36.4 | 15.7x | 10/10 | 6.0 | 94.9x | 7.28 | no | | |
| closure | 2000 | 374.5 | 25.3 | 14.8x | 10/10 | 9.3 | 40.3x | 5.06 | no | | |
| generator | 2000 | 275.4 | 30.3 | 9.1x | 10/10 | 23.1 | 11.9x | 6.07 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3050 ns, PHP 7 ns.
