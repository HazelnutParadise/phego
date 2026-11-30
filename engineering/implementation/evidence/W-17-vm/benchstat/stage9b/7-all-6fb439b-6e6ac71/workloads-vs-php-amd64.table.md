| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 45.8 | 17.7 | 2.6x | 10/10 | 3.8 | 12.0x | 3.55 | no | 4.36 | 13.62 |
| float | 2000 | 47.8 | 13.8 | 3.5x | 10/10 | 1.8 | 27.3x | 2.75 | no | 1.75 | 6.89 |
| concat | 2000 | 1098.0 | 91.9 | 12.0x | 10/10 | 64.4 | 17.1x | 18.37 | no | | |
| array_rw | 2000 | 215.9 | 21.3 | 10.1x | 10/10 | 5.8 | 37.2x | 4.26 | no | | |
| array_assoc | 2000 | 672.7 | 40.0 | 16.8x | 10/10 | 11.5 | 58.7x | 8.00 | no | | |
| array_foreach | 2000 | 188.2 | 16.9 | 11.1x | 10/10 | 5.1 | 37.0x | 3.38 | no | | |
| call | 2000 | 212.5 | 13.5 | 15.8x | 10/10 | 4.3 | 48.9x | 2.70 | no | 1.92 | |
| recursion | 5167 | 169.9 | 11.9 | 14.2x | 10/10 | 5.5 | 30.6x | 2.39 | no | 1.55 | 6.83 |
| method | 2000 | 764.6 | 36.4 | 21.0x | 10/10 | 6.0 | 127.5x | 7.29 | no | | |
| closure | 2000 | 376.5 | 25.7 | 14.7x | 10/10 | 9.4 | 40.0x | 5.14 | no | | |
| generator | 2000 | 277.4 | 30.5 | 9.1x | 10/10 | 22.8 | 12.2x | 6.11 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3134 ns, PHP 7 ns.
