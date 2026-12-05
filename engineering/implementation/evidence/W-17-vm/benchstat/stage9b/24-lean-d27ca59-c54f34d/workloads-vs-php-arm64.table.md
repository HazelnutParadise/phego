| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.2 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 15.21 |
| float | 2000 | 48.1 | 13.7 | 3.5x | 10/10 | 1.6 | 29.7x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 794.1 | 107.0 | 7.4x | 10/10 | 65.6 | 12.1x | 21.40 | no | | |
| array_rw | 2000 | 212.3 | 26.0 | 8.2x | 10/10 | 7.2 | 29.7x | 5.20 | no | | |
| array_assoc | 2000 | 342.9 | 51.8 | 6.6x | 10/10 | 16.8 | 20.5x | 10.35 | no | | |
| array_foreach | 2000 | 195.5 | 21.0 | 9.3x | 10/10 | 7.6 | 25.7x | 4.21 | no | | |
| call | 2000 | 202.4 | 17.8 | 11.4x | 10/10 | 5.9 | 34.3x | 3.56 | no | 1.96 | |
| recursion | 5167 | 166.6 | 15.9 | 10.5x | 10/10 | 7.4 | 22.6x | 3.18 | no | 1.18 | 7.23 |
| method | 2000 | 525.3 | 39.4 | 13.3x | 10/10 | 10.0 | 52.7x | 7.87 | no | | |
| closure | 2000 | 390.7 | 28.5 | 13.7x | 10/10 | 12.5 | 31.2x | 5.70 | no | | |
| generator | 2000 | 336.3 | 36.6 | 9.2x | 10/10 | 30.7 | 11.0x | 7.33 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4186 ns, PHP 11 ns.
