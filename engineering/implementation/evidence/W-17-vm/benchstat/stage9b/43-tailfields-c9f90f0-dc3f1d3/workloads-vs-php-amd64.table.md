| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 38.3 | 11.6 | 3.3x | 10/10 | 5.8 | 6.6x | 2.32 | no | 3.45 | 14.23 |
| float | 2000 | 40.0 | 10.2 | 3.9x | 10/10 | 1.0 | 38.4x | 2.03 | no | 1.03 | 7.30 |
| concat | 2000 | 485.8 | 68.2 | 7.1x | 10/10 | 46.6 | 10.4x | 13.64 | no | | |
| array_rw | 2000 | 150.4 | 16.8 | 9.0x | 10/10 | 5.8 | 26.1x | 3.35 | no | | |
| array_assoc | 2000 | 244.8 | 29.5 | 8.3x | 10/10 | 8.4 | 29.3x | 5.90 | no | | |
| array_foreach | 2000 | 134.3 | 13.4 | 10.0x | 10/10 | 4.1 | 32.5x | 2.68 | no | | |
| call | 2000 | 45.6 | 11.4 | 4.0x | 10/10 | 3.4 | 13.5x | 2.27 | no | 1.44 | |
| recursion | 5167 | 105.7 | 9.8 | 10.7x | 10/10 | 3.3 | 32.3x | 1.97 | no | 1.19 | 5.96 |
| method | 2000 | 333.7 | 24.4 | 13.7x | 10/10 | 5.3 | 63.1x | 4.87 | no | | |
| closure | 2000 | 235.7 | 18.9 | 12.5x | 10/10 | 7.1 | 33.3x | 3.78 | no | | |
| generator | 2000 | 197.4 | 23.5 | 8.4x | 10/10 | 18.3 | 10.8x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2342 ns, PHP 6 ns.
