| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.1 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.31 | no | 3.75 | 15.26 |
| float | 2000 | 42.5 | 13.7 | 3.1x | 10/10 | 1.6 | 26.2x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 792.9 | 106.9 | 7.4x | 10/10 | 65.6 | 12.1x | 21.39 | no | | |
| array_rw | 2000 | 215.6 | 26.0 | 8.3x | 10/10 | 7.1 | 30.2x | 5.20 | no | | |
| array_assoc | 2000 | 346.9 | 51.7 | 6.7x | 10/10 | 16.8 | 20.7x | 10.34 | no | | |
| array_foreach | 2000 | 198.7 | 21.1 | 9.4x | 10/10 | 7.6 | 26.1x | 4.21 | no | | |
| call | 2000 | 66.9 | 17.8 | 3.8x | 10/10 | 5.9 | 11.3x | 3.56 | no | 1.96 | |
| recursion | 5167 | 35.8 | 15.9 | 2.3x | 10/10 | 7.4 | 4.9x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 527.1 | 39.3 | 13.4x | 10/10 | 10.0 | 52.9x | 7.87 | no | | |
| closure | 2000 | 394.1 | 28.4 | 13.9x | 10/10 | 12.6 | 31.3x | 5.69 | no | | |
| generator | 2000 | 338.9 | 36.5 | 9.3x | 10/10 | 30.6 | 11.1x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3990 ns, PHP 11 ns.
