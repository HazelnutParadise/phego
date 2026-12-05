| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 45.9 | 17.7 | 2.6x | 10/10 | 3.8 | 12.0x | 3.54 | no | 4.36 | 13.63 |
| float | 2000 | 42.1 | 13.8 | 3.1x | 10/10 | 1.8 | 24.0x | 2.76 | no | 1.75 | 6.88 |
| concat | 2000 | 642.3 | 91.1 | 7.1x | 10/10 | 64.2 | 10.0x | 18.21 | no | | |
| array_rw | 2000 | 172.5 | 21.4 | 8.1x | 10/10 | 5.8 | 29.8x | 4.28 | no | | |
| array_assoc | 2000 | 313.9 | 39.8 | 7.9x | 10/10 | 11.4 | 27.5x | 7.95 | no | | |
| array_foreach | 2000 | 156.6 | 16.9 | 9.2x | 10/10 | 5.1 | 30.9x | 3.39 | no | | |
| call | 2000 | 61.4 | 13.5 | 4.6x | 10/10 | 4.2 | 14.7x | 2.69 | no | 1.92 | |
| recursion | 5167 | 150.6 | 11.9 | 12.6x | 10/10 | 5.6 | 27.1x | 2.38 | no | 1.55 | 6.80 |
| method | 2000 | 526.1 | 36.4 | 14.5x | 10/10 | 6.0 | 87.8x | 7.27 | no | | |
| closure | 2000 | 350.7 | 25.4 | 13.8x | 10/10 | 9.3 | 37.8x | 5.09 | no | | |
| generator | 2000 | 288.1 | 30.2 | 9.5x | 10/10 | 23.0 | 12.5x | 6.05 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2994 ns, PHP 7 ns.
