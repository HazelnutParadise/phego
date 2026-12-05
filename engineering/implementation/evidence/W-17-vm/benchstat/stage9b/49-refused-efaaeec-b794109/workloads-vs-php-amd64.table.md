| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 39.4 | 11.6 | 3.4x | 10/10 | 6.7 | 5.9x | 2.33 | no | 3.55 | 14.40 |
| float | 2000 | 43.5 | 10.2 | 4.2x | 10/10 | 1.1 | 41.3x | 2.05 | no | 1.03 | 7.07 |
| concat | 2000 | 507.5 | 69.2 | 7.3x | 10/10 | 47.8 | 10.6x | 13.84 | no | | |
| array_rw | 2000 | 157.2 | 17.8 | 8.8x | 10/10 | 5.8 | 27.2x | 3.56 | no | | |
| array_assoc | 2000 | 250.8 | 30.5 | 8.2x | 10/10 | 8.9 | 28.2x | 6.11 | no | | |
| array_foreach | 2000 | 142.8 | 13.6 | 10.5x | 10/10 | 4.3 | 33.6x | 2.73 | no | | |
| call | 2000 | 49.9 | 11.4 | 4.4x | 10/10 | 3.4 | 14.8x | 2.29 | no | 1.42 | |
| recursion | 5167 | 106.0 | 9.9 | 10.7x | 10/10 | 3.3 | 32.1x | 1.98 | no | 1.20 | 5.94 |
| method | 2000 | 344.9 | 24.6 | 14.0x | 10/10 | 5.3 | 64.8x | 4.92 | no | | |
| closure | 2000 | 244.8 | 19.0 | 12.9x | 10/10 | 7.4 | 33.2x | 3.81 | no | | |
| generator | 2000 | 200.6 | 23.5 | 8.5x | 10/10 | 18.3 | 11.0x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2976 ns, PHP 6 ns.
