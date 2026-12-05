| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 37.4 | 11.6 | 3.2x | 10/10 | 6.1 | 6.1x | 2.32 | no | 3.45 | 14.17 |
| float | 2000 | 42.2 | 10.2 | 4.2x | 10/10 | 1.0 | 40.7x | 2.03 | no | 1.03 | 7.24 |
| concat | 2000 | 483.8 | 67.9 | 7.1x | 10/10 | 46.5 | 10.4x | 13.58 | no | | |
| array_rw | 2000 | 146.9 | 16.6 | 8.8x | 10/10 | 5.8 | 25.5x | 3.33 | no | | |
| array_assoc | 2000 | 243.6 | 28.8 | 8.5x | 10/10 | 8.2 | 29.6x | 5.76 | no | | |
| array_foreach | 2000 | 137.1 | 13.2 | 10.4x | 10/10 | 4.0 | 33.9x | 2.63 | no | | |
| call | 2000 | 128.4 | 11.3 | 11.4x | 10/10 | 3.4 | 38.0x | 2.26 | no | 1.43 | |
| recursion | 5167 | 104.3 | 9.8 | 10.6x | 10/10 | 3.3 | 31.8x | 1.97 | no | 1.18 | 5.92 |
| method | 2000 | 345.8 | 24.4 | 14.2x | 10/10 | 5.3 | 65.6x | 4.87 | no | | |
| closure | 2000 | 247.3 | 18.9 | 13.1x | 10/10 | 6.9 | 35.9x | 3.78 | no | | |
| generator | 2000 | 192.7 | 23.5 | 8.2x | 10/10 | 18.2 | 10.6x | 4.70 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2299 ns, PHP 6 ns.
