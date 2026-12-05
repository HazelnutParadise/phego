| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.1 | 11.8 | 3.1x | 10/10 | 3.5 | 10.6x | 2.37 | no | 3.39 | 10.95 |
| float | 2000 | 31.8 | 9.4 | 3.4x | 10/10 | 1.3 | 25.1x | 1.87 | no | 1.22 | 5.96 |
| concat | 2000 | 426.1 | 56.8 | 7.5x | 10/10 | 40.5 | 10.5x | 11.35 | no | | |
| array_rw | 2000 | 148.8 | 13.8 | 10.8x | 10/10 | 4.2 | 35.7x | 2.76 | no | | |
| array_assoc | 2000 | 451.0 | 26.3 | 17.1x | 10/10 | 8.3 | 54.3x | 5.27 | no | | |
| array_foreach | 2000 | 129.8 | 10.8 | 12.0x | 10/10 | 3.6 | 35.7x | 2.17 | no | | |
| call | 2000 | 109.0 | 8.3 | 13.1x | 10/10 | 2.4 | 46.1x | 1.66 | no | 1.45 | |
| recursion | 5167 | 94.5 | 8.1 | 11.7x | 10/10 | 3.9 | 24.2x | 1.62 | no | 1.14 | 4.66 |
| method | 2000 | 299.8 | 22.4 | 13.4x | 10/10 | 4.8 | 61.9x | 4.47 | no | | |
| closure | 2000 | 240.2 | 15.8 | 15.2x | 10/10 | 6.3 | 37.9x | 3.16 | no | | |
| generator | 2000 | 164.7 | 19.0 | 8.7x | 10/10 | 15.3 | 10.7x | 3.81 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2326 ns, PHP 5 ns.
