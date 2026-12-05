| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 46.0 | 17.8 | 2.6x | 10/10 | 3.8 | 12.0x | 3.57 | no | 4.36 | 13.62 |
| float | 2000 | 42.3 | 13.5 | 3.1x | 10/10 | 1.8 | 24.2x | 2.70 | no | 1.75 | 6.88 |
| concat | 2000 | 635.6 | 90.9 | 7.0x | 10/10 | 64.9 | 9.8x | 18.19 | no | | |
| array_rw | 2000 | 178.5 | 21.0 | 8.5x | 10/10 | 5.8 | 30.7x | 4.20 | no | | |
| array_assoc | 2000 | 313.2 | 39.6 | 7.9x | 10/10 | 11.4 | 27.4x | 7.91 | no | | |
| array_foreach | 2000 | 153.9 | 16.8 | 9.2x | 10/10 | 5.1 | 30.3x | 3.36 | no | | |
| call | 2000 | 60.9 | 13.5 | 4.5x | 10/10 | 4.3 | 14.2x | 2.69 | no | 1.92 | |
| recursion | 5167 | 144.2 | 11.9 | 12.1x | 10/10 | 5.6 | 26.0x | 2.38 | no | 1.55 | 6.83 |
| method | 2000 | 538.7 | 36.7 | 14.7x | 10/10 | 6.0 | 90.0x | 7.34 | no | | |
| closure | 2000 | 354.0 | 25.1 | 14.1x | 10/10 | 9.3 | 38.0x | 5.03 | no | | |
| generator | 2000 | 282.8 | 30.4 | 9.3x | 10/10 | 22.9 | 12.4x | 6.09 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3008 ns, PHP 7 ns.
