| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.9 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 15.05 |
| float | 2000 | 42.5 | 13.7 | 3.1x | 10/10 | 1.6 | 26.2x | 2.74 | no | 1.92 | 8.28 |
| concat | 2000 | 797.4 | 107.1 | 7.4x | 10/10 | 65.7 | 12.1x | 21.41 | no | | |
| array_rw | 2000 | 220.0 | 25.7 | 8.6x | 10/10 | 7.2 | 30.7x | 5.14 | no | | |
| array_assoc | 2000 | 346.1 | 51.6 | 6.7x | 10/10 | 16.8 | 20.6x | 10.32 | no | | |
| array_foreach | 2000 | 199.8 | 21.1 | 9.5x | 10/10 | 7.5 | 26.5x | 4.21 | no | | |
| call | 2000 | 67.3 | 17.9 | 3.8x | 10/10 | 5.9 | 11.4x | 3.58 | no | 1.96 | |
| recursion | 5167 | 165.4 | 15.9 | 10.4x | 10/10 | 7.4 | 22.4x | 3.18 | no | 1.18 | 7.24 |
| method | 2000 | 527.6 | 39.4 | 13.4x | 10/10 | 10.0 | 52.8x | 7.88 | no | | |
| closure | 2000 | 393.6 | 28.7 | 13.7x | 10/10 | 12.6 | 31.4x | 5.73 | no | | |
| generator | 2000 | 337.6 | 36.5 | 9.2x | 10/10 | 30.7 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4277 ns, PHP 11 ns.
