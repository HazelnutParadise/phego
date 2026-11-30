| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.6 | 16.5 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 12.95 |
| float | 2000 | 47.4 | 13.7 | 3.5x | 10/10 | 1.6 | 29.3x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 1330.6 | 106.9 | 12.4x | 10/10 | 65.6 | 20.3x | 21.39 | no | | |
| array_rw | 2000 | 276.8 | 25.7 | 10.8x | 10/10 | 7.1 | 38.7x | 5.14 | no | | |
| array_assoc | 2000 | 693.8 | 51.7 | 13.4x | 10/10 | 16.7 | 41.4x | 10.34 | no | | |
| array_foreach | 2000 | 232.1 | 21.0 | 11.0x | 10/10 | 7.6 | 30.4x | 4.21 | no | | |
| call | 2000 | 235.8 | 17.8 | 13.2x | 10/10 | 5.9 | 40.0x | 3.56 | no | 1.97 | |
| recursion | 5167 | 200.9 | 15.9 | 12.6x | 10/10 | 7.4 | 27.2x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 723.2 | 39.4 | 18.4x | 10/10 | 10.0 | 72.5x | 7.87 | no | | |
| closure | 2000 | 427.2 | 28.5 | 15.0x | 10/10 | 12.5 | 34.1x | 5.71 | no | | |
| generator | 2000 | 336.5 | 36.5 | 9.2x | 10/10 | 30.6 | 11.0x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4298 ns, PHP 11 ns.
