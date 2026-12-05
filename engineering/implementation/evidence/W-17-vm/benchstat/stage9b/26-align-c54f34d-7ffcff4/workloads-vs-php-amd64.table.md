| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 45.8 | 17.7 | 2.6x | 10/10 | 3.8 | 12.0x | 3.54 | no | 4.36 | 13.96 |
| float | 2000 | 45.5 | 13.8 | 3.3x | 10/10 | 1.8 | 26.0x | 2.75 | no | 1.75 | 6.88 |
| concat | 2000 | 642.5 | 90.6 | 7.1x | 10/10 | 64.0 | 10.0x | 18.12 | no | | |
| array_rw | 2000 | 192.5 | 21.2 | 9.1x | 10/10 | 5.8 | 33.0x | 4.24 | no | | |
| array_assoc | 2000 | 315.1 | 39.9 | 7.9x | 10/10 | 11.4 | 27.6x | 7.98 | no | | |
| array_foreach | 2000 | 160.4 | 17.5 | 9.2x | 10/10 | 5.1 | 31.5x | 3.50 | no | | |
| call | 2000 | 190.1 | 13.5 | 14.1x | 10/10 | 4.7 | 40.3x | 2.69 | no | 1.92 | |
| recursion | 5167 | 145.6 | 11.9 | 12.2x | 10/10 | 5.5 | 26.4x | 2.38 | no | 1.41 | 6.77 |
| method | 2000 | 553.5 | 36.2 | 15.3x | 10/10 | 6.0 | 92.1x | 7.23 | no | | |
| closure | 2000 | 368.3 | 25.3 | 14.6x | 10/10 | 9.3 | 39.6x | 5.06 | no | | |
| generator | 2000 | 289.0 | 30.4 | 9.5x | 10/10 | 22.9 | 12.6x | 6.08 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3070 ns, PHP 7 ns.
