| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 59.0 | 22.8 | 2.6x | 10/10 | 4.9 | 12.0x | 4.56 | no | 5.62 | 17.57 |
| float | 2000 | 57.0 | 17.7 | 3.2x | 10/10 | 2.3 | 25.3x | 3.53 | no | 2.25 | 8.89 |
| concat | 2000 | 838.7 | 114.1 | 7.3x | 10/10 | 80.5 | 10.4x | 22.83 | no | | |
| array_rw | 2000 | 272.7 | 27.0 | 10.1x | 10/10 | 7.5 | 36.5x | 5.40 | no | | |
| array_assoc | 2000 | 867.1 | 51.9 | 16.7x | 10/10 | 14.7 | 59.0x | 10.37 | no | | |
| array_foreach | 2000 | 239.7 | 21.6 | 11.1x | 10/10 | 6.6 | 36.5x | 4.31 | no | | |
| call | 2000 | 227.2 | 17.4 | 13.1x | 10/10 | 5.5 | 41.6x | 3.47 | no | 2.47 | |
| recursion | 5167 | 193.3 | 15.4 | 12.6x | 10/10 | 7.2 | 26.7x | 3.07 | no | 2.00 | 8.83 |
| method | 2000 | 702.1 | 49.2 | 14.3x | 10/10 | 7.7 | 90.6x | 9.84 | no | | |
| closure | 2000 | 464.8 | 32.4 | 14.4x | 10/10 | 12.0 | 38.7x | 6.47 | no | | |
| generator | 2000 | 375.1 | 39.2 | 9.6x | 10/10 | 29.5 | 12.7x | 7.85 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4205 ns, PHP 9 ns.
