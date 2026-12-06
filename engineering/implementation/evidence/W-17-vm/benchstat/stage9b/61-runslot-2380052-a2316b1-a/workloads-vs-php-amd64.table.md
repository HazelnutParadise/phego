| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 61.7 | 21.6 | 2.9x | 10/10 | 4.4 | 14.2x | 4.31 | no | 4.92 | 20.49 |
| float | 2000 | 55.9 | 19.5 | 2.9x | 10/10 | 2.2 | 25.6x | 3.90 | no | 2.17 | 9.70 |
| concat | 2000 | 774.8 | 111.6 | 6.9x | 10/10 | 88.5 | 8.8x | 22.31 | no | | |
| array_rw | 2000 | 224.5 | 28.5 | 7.9x | 10/10 | 7.0 | 32.1x | 5.71 | no | | |
| array_assoc | 2000 | 392.3 | 52.2 | 7.5x | 10/10 | 13.3 | 29.5x | 10.45 | no | | |
| array_foreach | 2000 | 204.7 | 23.5 | 8.7x | 10/10 | 6.0 | 34.1x | 4.71 | no | | |
| call | 2000 | 74.9 | 18.8 | 4.0x | 10/10 | 4.7 | 15.9x | 3.77 | no | 2.50 | |
| recursion | 5167 | 44.2 | 15.0 | 2.9x | 10/10 | 6.4 | 7.0x | 3.00 | no | 1.64 | 9.06 |
| method | 2000 | 196.7 | 42.3 | 4.6x | 10/10 | 6.8 | 28.9x | 8.46 | no | | |
| closure | 2000 | 96.6 | 32.4 | 3.0x | 10/10 | 10.9 | 8.8x | 6.49 | no | | |
| generator | 2000 | 326.8 | 40.0 | 8.2x | 10/10 | 28.7 | 11.4x | 8.00 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4172 ns, PHP 10 ns.
