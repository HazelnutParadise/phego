| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 48.9 | 17.8 | 2.7x | 10/10 | 3.9 | 12.7x | 3.57 | no | 4.41 | 13.83 |
| float | 2000 | 44.7 | 13.9 | 3.2x | 10/10 | 1.8 | 25.3x | 2.78 | no | 1.77 | 7.00 |
| concat | 2000 | 655.9 | 93.8 | 7.0x | 10/10 | 64.8 | 10.1x | 18.75 | no | | |
| array_rw | 2000 | 177.9 | 21.9 | 8.1x | 10/10 | 5.9 | 30.2x | 4.38 | no | | |
| array_assoc | 2000 | 321.8 | 41.0 | 7.9x | 10/10 | 11.6 | 27.7x | 8.19 | no | | |
| array_foreach | 2000 | 168.6 | 17.3 | 9.8x | 10/10 | 5.2 | 32.6x | 3.45 | no | | |
| call | 2000 | 61.9 | 13.8 | 4.5x | 10/10 | 4.5 | 13.9x | 2.75 | no | 1.95 | |
| recursion | 5167 | 32.4 | 12.2 | 2.6x | 10/10 | 6.0 | 5.4x | 2.45 | no | 1.57 | 6.88 |
| method | 2000 | 182.9 | 37.5 | 4.9x | 10/10 | 6.1 | 29.9x | 7.51 | no | | |
| closure | 2000 | 77.6 | 25.9 | 3.0x | 10/10 | 9.7 | 8.0x | 5.19 | no | | |
| generator | 2000 | 284.9 | 31.1 | 9.2x | 10/10 | 23.2 | 12.3x | 6.22 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 3181 ns, PHP 7 ns.
