| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 62.0 | 21.5 | 2.9x | 10/10 | 4.4 | 14.2x | 4.29 | no | 4.97 | 16.40 |
| float | 2000 | 55.8 | 19.3 | 2.9x | 10/10 | 2.2 | 25.6x | 3.85 | no | 2.17 | 7.95 |
| concat | 2000 | 758.4 | 112.2 | 6.8x | 10/10 | 89.5 | 8.5x | 22.45 | no | | |
| array_rw | 2000 | 217.6 | 28.3 | 7.7x | 10/10 | 7.1 | 30.7x | 5.66 | no | | |
| array_assoc | 2000 | 388.1 | 52.2 | 7.4x | 10/10 | 13.2 | 29.5x | 10.45 | no | | |
| array_foreach | 2000 | 208.3 | 23.5 | 8.9x | 10/10 | 6.0 | 34.7x | 4.71 | no | | |
| call | 2000 | 74.8 | 19.0 | 3.9x | 10/10 | 4.7 | 15.9x | 3.80 | no | 2.19 | |
| recursion | 5167 | 43.6 | 14.9 | 2.9x | 10/10 | 6.4 | 6.8x | 2.99 | no | 1.80 | 8.53 |
| method | 2000 | 199.6 | 47.2 | 4.2x | 10/10 | 6.8 | 29.3x | 9.43 | no | | |
| closure | 2000 | 97.0 | 32.7 | 3.0x | 10/10 | 10.9 | 8.9x | 6.55 | no | | |
| generator | 2000 | 333.7 | 39.8 | 8.4x | 10/10 | 28.7 | 11.6x | 7.95 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4133 ns, PHP 10 ns.
