| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 106.3 | 16.6 | 6.4x | 10/10 | 4.1 | 26.0x | 3.31 | no | 3.75 | 12.99 |
| float | 2000 | 89.1 | 13.7 | 6.5x | 10/10 | 1.6 | 55.0x | 2.73 | no | 1.92 | 6.50 |
| concat | 2000 | 1345.5 | 107.0 | 12.6x | 10/10 | 65.6 | 20.5x | 21.41 | no | | |
| array_rw | 2000 | 680.7 | 26.0 | 26.2x | 10/10 | 7.2 | 95.2x | 5.20 | no | | |
| array_assoc | 2000 | 958.0 | 51.8 | 18.5x | 10/10 | 16.8 | 57.1x | 10.35 | no | | |
| array_foreach | 2000 | 398.1 | 21.0 | 18.9x | 10/10 | 7.5 | 52.8x | 4.21 | no | | |
| call | 2000 | 266.6 | 17.8 | 14.9x | 10/10 | 5.9 | 45.4x | 3.57 | no | 1.97 | |
| recursion | 5167 | 200.6 | 15.9 | 12.6x | 10/10 | 7.4 | 27.1x | 3.18 | no | 1.18 | 6.90 |
| method | 2000 | 729.8 | 39.4 | 18.5x | 10/10 | 10.0 | 73.2x | 7.87 | no | | |
| closure | 2000 | 428.1 | 28.4 | 15.1x | 10/10 | 12.4 | 34.5x | 5.68 | no | | |
| generator | 2000 | 332.9 | 36.5 | 9.1x | 10/10 | 30.6 | 10.9x | 7.30 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4190 ns, PHP 11 ns.
