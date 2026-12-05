| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 60.5 | 21.5 | 2.8x | 10/10 | 4.4 | 13.9x | 4.29 | no | 4.97 | 15.89 |
| float | 2000 | 55.7 | 19.0 | 2.9x | 10/10 | 2.2 | 25.6x | 3.80 | no | 2.17 | 7.95 |
| concat | 2000 | 795.7 | 111.7 | 7.1x | 10/10 | 89.2 | 8.9x | 22.34 | no | | |
| array_rw | 2000 | 214.3 | 28.3 | 7.6x | 10/10 | 7.0 | 30.6x | 5.67 | no | | |
| array_assoc | 2000 | 381.2 | 52.1 | 7.3x | 10/10 | 13.2 | 28.9x | 10.41 | no | | |
| array_foreach | 2000 | 203.1 | 23.6 | 8.6x | 10/10 | 6.0 | 33.9x | 4.71 | no | | |
| call | 2000 | 78.0 | 18.9 | 4.1x | 10/10 | 4.7 | 16.6x | 3.79 | no | 2.19 | |
| recursion | 5167 | 181.3 | 15.0 | 12.1x | 10/10 | 6.4 | 28.5x | 2.99 | no | 1.80 | 8.42 |
| method | 2000 | 639.3 | 44.2 | 14.5x | 10/10 | 6.8 | 94.2x | 8.84 | no | | |
| closure | 2000 | 421.3 | 32.8 | 12.9x | 10/10 | 10.9 | 38.7x | 6.56 | no | | |
| generator | 2000 | 340.2 | 40.9 | 8.3x | 10/10 | 28.6 | 11.9x | 8.18 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4036 ns, PHP 10 ns.
