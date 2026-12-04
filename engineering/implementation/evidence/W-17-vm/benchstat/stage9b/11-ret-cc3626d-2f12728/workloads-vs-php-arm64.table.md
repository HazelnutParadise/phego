| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.7 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.14 |
| float | 2000 | 47.9 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 1318.4 | 107.0 | 12.3x | 10/10 | 65.5 | 20.1x | 21.40 | no | | |
| array_rw | 2000 | 279.7 | 25.7 | 10.9x | 10/10 | 7.1 | 39.1x | 5.14 | no | | |
| array_assoc | 2000 | 710.4 | 51.8 | 13.7x | 10/10 | 16.8 | 42.3x | 10.35 | no | | |
| array_foreach | 2000 | 238.5 | 21.0 | 11.3x | 10/10 | 7.5 | 31.7x | 4.21 | no | | |
| call | 2000 | 201.2 | 17.8 | 11.3x | 10/10 | 5.9 | 34.2x | 3.57 | no | 1.96 | |
| recursion | 5167 | 164.4 | 15.9 | 10.4x | 10/10 | 7.4 | 22.2x | 3.18 | no | 1.18 | 7.22 |
| method | 2000 | 692.3 | 39.4 | 17.6x | 10/10 | 10.0 | 69.4x | 7.88 | no | | |
| closure | 2000 | 391.2 | 28.4 | 13.8x | 10/10 | 12.5 | 31.3x | 5.69 | no | | |
| generator | 2000 | 337.0 | 36.7 | 9.2x | 10/10 | 30.6 | 11.0x | 7.34 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4112 ns, PHP 11 ns.
