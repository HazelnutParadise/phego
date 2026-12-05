| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 44.1 | 16.6 | 2.7x | 10/10 | 4.1 | 10.8x | 3.32 | no | 3.75 | 13.02 |
| float | 2000 | 47.7 | 13.7 | 3.5x | 10/10 | 1.6 | 29.4x | 2.74 | no | 1.92 | 6.51 |
| concat | 2000 | 804.1 | 107.2 | 7.5x | 10/10 | 65.7 | 12.2x | 21.43 | no | | |
| array_rw | 2000 | 218.1 | 26.0 | 8.4x | 10/10 | 7.2 | 30.5x | 5.21 | no | | |
| array_assoc | 2000 | 344.6 | 51.8 | 6.6x | 10/10 | 16.8 | 20.6x | 10.37 | no | | |
| array_foreach | 2000 | 200.0 | 21.1 | 9.5x | 10/10 | 7.5 | 26.5x | 4.22 | no | | |
| call | 2000 | 204.2 | 17.8 | 11.5x | 10/10 | 5.9 | 34.7x | 3.56 | no | 1.97 | |
| recursion | 5167 | 168.3 | 15.9 | 10.6x | 10/10 | 7.4 | 22.8x | 3.18 | no | 1.18 | 6.90 |
| method | 2000 | 528.9 | 39.4 | 13.4x | 10/10 | 10.0 | 53.0x | 7.88 | no | | |
| closure | 2000 | 394.8 | 28.5 | 13.9x | 10/10 | 12.5 | 31.5x | 5.70 | no | | |
| generator | 2000 | 342.1 | 36.6 | 9.4x | 10/10 | 30.6 | 11.2x | 7.32 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4168 ns, PHP 11 ns.
