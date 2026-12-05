| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.6 | 2.6x | 10/10 | 4.1 | 10.7x | 3.32 | no | 3.75 | 12.86 |
| float | 2000 | 42.2 | 13.7 | 3.1x | 10/10 | 1.6 | 26.0x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 793.2 | 106.9 | 7.4x | 10/10 | 65.6 | 12.1x | 21.38 | no | | |
| array_rw | 2000 | 212.7 | 26.0 | 8.2x | 10/10 | 7.2 | 29.7x | 5.20 | no | | |
| array_assoc | 2000 | 346.6 | 51.7 | 6.7x | 10/10 | 16.8 | 20.7x | 10.35 | no | | |
| array_foreach | 2000 | 196.8 | 21.1 | 9.3x | 10/10 | 7.5 | 26.2x | 4.21 | no | | |
| call | 2000 | 67.0 | 17.8 | 3.8x | 10/10 | 5.9 | 11.4x | 3.56 | no | 1.97 | |
| recursion | 5167 | 162.3 | 15.9 | 10.2x | 10/10 | 7.4 | 22.0x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 523.6 | 39.4 | 13.3x | 10/10 | 10.0 | 52.5x | 7.88 | no | | |
| closure | 2000 | 392.2 | 28.4 | 13.8x | 10/10 | 12.5 | 31.3x | 5.68 | no | | |
| generator | 2000 | 335.9 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.31 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4115 ns, PHP 11 ns.
