| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 35.7 | 11.3 | 3.2x | 10/10 | 3.4 | 10.6x | 2.26 | no | 3.22 | 10.40 |
| float | 2000 | 31.0 | 8.9 | 3.5x | 10/10 | 1.2 | 25.9x | 1.78 | no | 1.16 | 5.57 |
| concat | 2000 | 407.3 | 54.3 | 7.5x | 10/10 | 36.0 | 11.3x | 10.87 | no | | |
| array_rw | 2000 | 118.3 | 12.9 | 9.2x | 10/10 | 4.0 | 29.9x | 2.57 | no | | |
| array_assoc | 2000 | 232.8 | 25.0 | 9.3x | 10/10 | 7.9 | 29.6x | 5.00 | no | | |
| array_foreach | 2000 | 104.7 | 10.5 | 10.0x | 10/10 | 3.4 | 30.5x | 2.10 | no | | |
| call | 2000 | 100.0 | 7.9 | 12.7x | 10/10 | 2.2 | 44.8x | 1.58 | no | 1.36 | |
| recursion | 5167 | 89.3 | 7.7 | 11.6x | 10/10 | 3.7 | 24.3x | 1.53 | no | 1.08 | 4.45 |
| method | 2000 | 274.1 | 21.1 | 13.0x | 10/10 | 4.6 | 59.8x | 4.23 | no | | |
| closure | 2000 | 203.8 | 14.9 | 13.7x | 10/10 | 6.0 | 34.0x | 2.98 | no | | |
| generator | 2000 | 154.2 | 18.0 | 8.6x | 10/10 | 14.6 | 10.5x | 3.60 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 2206 ns, PHP 5 ns.
