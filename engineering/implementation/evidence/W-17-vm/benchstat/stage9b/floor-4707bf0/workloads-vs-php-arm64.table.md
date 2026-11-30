| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 103.0 | 16.5 | 6.2x | 10/10 | 4.1 | 25.2x | 3.31 | no | 3.75 | 12.85 |
| float | 2000 | 505.2 | 13.7 | 36.9x | 10/10 | 1.6 | 311.9x | 2.74 | no | 1.92 | 6.50 |
| concat | 2000 | 1286.6 | 107.0 | 12.0x | 10/10 | 65.6 | 19.6x | 21.40 | no | | |
| array_rw | 2000 | 673.1 | 26.0 | 25.9x | 10/10 | 7.1 | 94.2x | 5.20 | no | | |
| array_assoc | 2000 | 954.2 | 51.4 | 18.6x | 10/10 | 16.8 | 56.9x | 10.28 | no | | |
| array_foreach | 2000 | 392.4 | 21.1 | 18.6x | 10/10 | 7.6 | 51.9x | 4.21 | no | | |
| call | 2000 | 264.8 | 17.8 | 14.9x | 10/10 | 5.9 | 45.0x | 3.56 | no | 1.97 | |
| recursion | 5167 | 206.4 | 15.9 | 13.0x | 10/10 | 7.4 | 27.9x | 3.18 | no | 1.18 | 6.89 |
| method | 2000 | 720.4 | 39.4 | 18.3x | 10/10 | 10.0 | 72.2x | 7.88 | no | | |
| closure | 2000 | 424.7 | 28.5 | 14.9x | 10/10 | 12.6 | 33.8x | 5.71 | no | | |
| generator | 2000 | 331.9 | 36.5 | 9.1x | 10/10 | 30.6 | 10.8x | 7.30 | no | | |

Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 5056 ns, PHP 11 ns.
