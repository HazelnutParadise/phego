| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 15.11 |
| float | 2000 | 48.0 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.73 | no | 1.92 | 8.27 |
| concat | 2000 | 798.3 | 107.0 | 7.5x | 10/10 | 65.6 | 12.2x | 21.40 | no | | |
| array_rw | 2000 | 277.6 | 25.7 | 10.8x | 10/10 | 7.1 | 38.8x | 5.14 | no | | |
| array_assoc | 2000 | 690.5 | 51.7 | 13.4x | 10/10 | 16.8 | 41.2x | 10.34 | no | | |
| array_foreach | 2000 | 230.3 | 21.0 | 10.9x | 10/10 | 7.7 | 30.0x | 4.21 | no | | |
| call | 2000 | 203.5 | 17.9 | 11.4x | 10/10 | 5.9 | 34.5x | 3.57 | no | 1.96 | |
| recursion | 5167 | 167.3 | 15.9 | 10.5x | 10/10 | 7.4 | 22.6x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 528.9 | 39.4 | 13.4x | 10/10 | 10.0 | 53.0x | 7.87 | no | | |
| closure | 2000 | 395.4 | 28.6 | 13.8x | 10/10 | 12.6 | 31.4x | 5.72 | no | | |
| generator | 2000 | 332.2 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4189 ns, PHP 11 ns.
