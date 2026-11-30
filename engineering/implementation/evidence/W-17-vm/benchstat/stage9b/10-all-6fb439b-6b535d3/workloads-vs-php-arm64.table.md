| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 43.8 | 16.5 | 2.6x | 10/10 | 4.1 | 10.7x | 3.31 | no | 3.75 | 12.99 |
| float | 2000 | 47.9 | 13.7 | 3.5x | 10/10 | 1.6 | 29.6x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 1350.6 | 107.0 | 12.6x | 10/10 | 65.5 | 20.6x | 21.40 | no | | |
| array_rw | 2000 | 278.0 | 25.9 | 10.7x | 10/10 | 7.1 | 38.9x | 5.18 | no | | |
| array_assoc | 2000 | 685.1 | 51.5 | 13.3x | 10/10 | 16.8 | 40.8x | 10.31 | no | | |
| array_foreach | 2000 | 232.8 | 21.1 | 11.0x | 10/10 | 7.5 | 30.9x | 4.22 | no | | |
| call | 2000 | 234.5 | 17.8 | 13.2x | 10/10 | 5.9 | 39.8x | 3.56 | no | 1.97 | |
| recursion | 5167 | 200.9 | 15.9 | 12.6x | 10/10 | 7.4 | 27.2x | 3.18 | no | 1.18 | 6.91 |
| method | 2000 | 716.5 | 39.3 | 18.2x | 10/10 | 10.0 | 71.8x | 7.87 | no | | |
| closure | 2000 | 428.7 | 28.3 | 15.1x | 10/10 | 12.5 | 34.2x | 5.67 | no | | |
| generator | 2000 | 333.8 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4309 ns, PHP 11 ns.
