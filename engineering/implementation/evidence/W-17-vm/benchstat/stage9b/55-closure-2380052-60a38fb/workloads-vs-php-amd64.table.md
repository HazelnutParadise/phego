| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 46.5 | 17.7 | 2.6x | 10/10 | 3.8 | 12.2x | 3.54 | no | 4.36 | 14.72 |
| float | 2000 | 41.8 | 13.9 | 3.0x | 10/10 | 1.8 | 23.9x | 2.77 | no | 1.74 | 6.89 |
| concat | 2000 | 637.7 | 90.7 | 7.0x | 10/10 | 64.4 | 9.9x | 18.15 | no | | |
| array_rw | 2000 | 172.8 | 21.0 | 8.2x | 10/10 | 5.8 | 29.8x | 4.20 | no | | |
| array_assoc | 2000 | 315.3 | 39.6 | 8.0x | 10/10 | 11.4 | 27.6x | 7.92 | no | | |
| array_foreach | 2000 | 154.8 | 16.7 | 9.3x | 10/10 | 5.1 | 30.4x | 3.34 | no | | |
| call | 2000 | 62.2 | 13.5 | 4.6x | 10/10 | 4.2 | 14.8x | 2.69 | no | 1.92 | |
| recursion | 5167 | 31.7 | 11.9 | 2.7x | 10/10 | 5.6 | 5.7x | 2.38 | no | 1.41 | 6.78 |
| method | 2000 | 548.9 | 36.8 | 14.9x | 10/10 | 6.0 | 91.7x | 7.36 | no | | |
| closure | 2000 | 86.2 | 25.4 | 3.4x | 10/10 | 9.3 | 9.3x | 5.08 | no | | |
| generator | 2000 | 294.4 | 30.3 | 9.7x | 10/10 | 23.0 | 12.8x | 6.06 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2998 ns, PHP 7 ns.
