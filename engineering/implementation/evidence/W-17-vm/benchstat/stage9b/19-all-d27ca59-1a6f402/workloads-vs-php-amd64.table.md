| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 47.7 | 15.8 | 3.0x | 10/10 | 7.0 | 6.8x | 3.15 | no | 4.38 | 17.93 |
| float | 2000 | 60.1 | 13.3 | 4.5x | 10/10 | 1.9 | 31.0x | 2.65 | no | 1.30 | 9.09 |
| concat | 2000 | 625.6 | 93.8 | 6.7x | 10/10 | 67.9 | 9.2x | 18.77 | no | | |
| array_rw | 2000 | 188.7 | 21.0 | 9.0x | 10/10 | 7.3 | 25.8x | 4.19 | no | | |
| array_assoc | 2000 | 296.6 | 36.8 | 8.1x | 10/10 | 10.3 | 28.7x | 7.35 | no | | |
| array_foreach | 2000 | 166.8 | 16.4 | 10.2x | 10/10 | 5.4 | 30.6x | 3.28 | no | | |
| call | 2000 | 163.5 | 14.8 | 11.0x | 10/10 | 4.3 | 38.3x | 2.97 | no | 1.88 | |
| recursion | 5167 | 129.8 | 12.7 | 10.3x | 10/10 | 4.2 | 31.2x | 2.53 | no | 1.64 | 7.33 |
| method | 2000 | 456.7 | 31.1 | 14.7x | 10/10 | 6.7 | 67.8x | 6.22 | no | | |
| closure | 2000 | 321.4 | 25.4 | 12.6x | 10/10 | 8.6 | 37.4x | 5.08 | no | | |
| generator | 2000 | 269.6 | 32.9 | 8.2x | 10/10 | 25.6 | 10.5x | 6.57 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3542 ns, PHP 7 ns.
