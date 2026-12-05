| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 46.0 | 17.7 | 2.6x | 10/10 | 3.8 | 12.0x | 3.54 | no | 4.36 | 13.62 |
| float | 2000 | 42.4 | 13.9 | 3.1x | 10/10 | 1.8 | 24.2x | 2.78 | no | 1.74 | 6.88 |
| concat | 2000 | 651.1 | 91.1 | 7.1x | 10/10 | 65.7 | 9.9x | 18.22 | no | | |
| array_rw | 2000 | 173.2 | 21.3 | 8.1x | 10/10 | 5.8 | 30.1x | 4.26 | no | | |
| array_assoc | 2000 | 314.1 | 39.6 | 7.9x | 10/10 | 11.4 | 27.6x | 7.92 | no | | |
| array_foreach | 2000 | 156.8 | 17.2 | 9.1x | 10/10 | 5.1 | 30.8x | 3.45 | no | | |
| call | 2000 | 182.4 | 13.5 | 13.5x | 10/10 | 4.2 | 43.5x | 2.69 | no | 1.92 | |
| recursion | 5167 | 148.2 | 11.9 | 12.5x | 10/10 | 5.6 | 26.5x | 2.38 | no | 1.55 | 6.85 |
| method | 2000 | 582.8 | 36.2 | 16.1x | 10/10 | 6.0 | 97.3x | 7.24 | no | | |
| closure | 2000 | 387.8 | 25.4 | 15.2x | 10/10 | 9.3 | 41.7x | 5.09 | no | | |
| generator | 2000 | 300.8 | 30.5 | 9.9x | 10/10 | 22.7 | 13.2x | 6.10 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2956 ns, PHP 7 ns.
