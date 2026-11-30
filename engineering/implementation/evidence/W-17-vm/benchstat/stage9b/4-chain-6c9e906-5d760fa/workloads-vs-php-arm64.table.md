| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 50.4 | 16.6 | 3.0x | 10/10 | 4.1 | 12.3x | 3.31 | no | 3.75 | 15.12 |
| float | 2000 | 49.2 | 13.7 | 3.6x | 10/10 | 1.6 | 30.3x | 2.74 | no | 1.92 | 8.27 |
| concat | 2000 | 1321.1 | 107.0 | 12.3x | 10/10 | 65.6 | 20.1x | 21.40 | no | | |
| array_rw | 2000 | 680.0 | 26.0 | 26.2x | 10/10 | 7.2 | 95.1x | 5.19 | no | | |
| array_assoc | 2000 | 940.5 | 51.7 | 18.2x | 10/10 | 16.8 | 56.1x | 10.35 | no | | |
| array_foreach | 2000 | 399.7 | 21.1 | 19.0x | 10/10 | 7.6 | 52.5x | 4.21 | no | | |
| call | 2000 | 264.5 | 17.8 | 14.8x | 10/10 | 5.9 | 44.9x | 3.57 | no | 1.96 | |
| recursion | 5167 | 208.9 | 15.9 | 13.2x | 10/10 | 7.4 | 28.3x | 3.17 | no | 1.18 | 7.23 |
| method | 2000 | 720.5 | 39.4 | 18.3x | 10/10 | 10.0 | 72.2x | 7.87 | no | | |
| closure | 2000 | 423.0 | 28.4 | 14.9x | 10/10 | 12.5 | 33.7x | 5.69 | no | | |
| generator | 2000 | 331.6 | 36.5 | 9.1x | 10/10 | 30.6 | 10.8x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4246 ns, PHP 11 ns.
