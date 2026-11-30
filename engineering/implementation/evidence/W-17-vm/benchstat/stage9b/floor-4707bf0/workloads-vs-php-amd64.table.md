| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 67.7 | 11.7 | 5.8x | 10/10 | 3.4 | 19.7x | 2.34 | no | 3.32 | 10.86 |
| float | 2000 | 258.9 | 9.3 | 27.9x | 10/10 | 1.2 | 208.0x | 1.86 | no | 1.20 | 5.87 |
| concat | 2000 | 803.3 | 56.7 | 14.2x | 10/10 | 37.9 | 21.2x | 11.34 | no | | |
| array_rw | 2000 | 423.3 | 13.5 | 31.3x | 10/10 | 4.1 | 102.6x | 2.70 | no | | |
| array_assoc | 2000 | 658.1 | 25.7 | 25.6x | 10/10 | 8.3 | 79.0x | 5.14 | no | | |
| array_foreach | 2000 | 234.5 | 10.9 | 21.5x | 10/10 | 3.6 | 65.4x | 2.18 | no | | |
| call | 2000 | 147.6 | 8.2 | 18.0x | 10/10 | 2.3 | 63.2x | 1.64 | no | 1.42 | |
| recursion | 5167 | 114.7 | 8.0 | 14.4x | 10/10 | 3.9 | 29.6x | 1.60 | no | 1.12 | 4.67 |
| method | 2000 | 535.8 | 22.2 | 24.1x | 10/10 | 4.8 | 111.8x | 4.44 | no | | |
| closure | 2000 | 315.4 | 15.0 | 21.0x | 10/10 | 6.3 | 50.3x | 3.00 | no | | |
| generator | 2000 | 161.8 | 18.7 | 8.7x | 10/10 | 15.3 | 10.6x | 3.73 | no | | |

Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3824 ns, PHP 5 ns.
