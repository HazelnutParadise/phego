| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.0 | 11.9 | 3.2x | 10/10 | 3.5 | 10.9x | 2.38 | no | 3.41 | 10.92 |
| float | 2000 | 31.7 | 10.1 | 3.1x | 10/10 | 1.3 | 25.1x | 2.02 | no | 1.22 | 5.97 |
| concat | 2000 | 442.2 | 57.2 | 7.7x | 10/10 | 38.2 | 11.6x | 11.44 | no | | |
| array_rw | 2000 | 126.7 | 13.8 | 9.2x | 10/10 | 4.2 | 30.5x | 2.76 | no | | |
| array_assoc | 2000 | 251.2 | 26.3 | 9.6x | 10/10 | 8.4 | 29.8x | 5.26 | no | | |
| array_foreach | 2000 | 115.4 | 11.2 | 10.3x | 10/10 | 3.7 | 31.4x | 2.24 | no | | |
| call | 2000 | 42.7 | 8.4 | 5.1x | 10/10 | 2.4 | 17.9x | 1.68 | no | 1.43 | |
| recursion | 5167 | 96.6 | 8.2 | 11.7x | 10/10 | 3.9 | 24.6x | 1.64 | no | 1.14 | 4.69 |
| method | 2000 | 311.0 | 22.8 | 13.6x | 10/10 | 4.9 | 62.9x | 4.57 | no | | |
| closure | 2000 | 227.1 | 15.6 | 14.6x | 10/10 | 6.4 | 35.3x | 3.11 | no | | |
| generator | 2000 | 166.3 | 19.0 | 8.7x | 10/10 | 15.5 | 10.7x | 3.80 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2435 ns, PHP 5 ns.
