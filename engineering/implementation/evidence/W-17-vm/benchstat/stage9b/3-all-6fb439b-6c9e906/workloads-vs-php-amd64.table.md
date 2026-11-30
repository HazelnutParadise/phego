| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 123.1 | 22.3 | 5.5x | 10/10 | 4.4 | 28.2x | 4.45 | no | 4.92 | 20.38 |
| float | 2000 | 102.3 | 19.8 | 5.2x | 10/10 | 2.2 | 46.9x | 3.95 | no | 2.17 | 9.70 |
| concat | 2000 | 1267.0 | 112.2 | 11.3x | 10/10 | 89.0 | 14.2x | 22.43 | no | | |
| array_rw | 2000 | 650.3 | 28.2 | 23.1x | 10/10 | 7.1 | 92.0x | 5.63 | no | | |
| array_assoc | 2000 | 937.6 | 52.3 | 17.9x | 10/10 | 13.2 | 71.0x | 10.47 | no | | |
| array_foreach | 2000 | 391.8 | 23.5 | 16.6x | 10/10 | 6.0 | 64.9x | 4.71 | no | | |
| call | 2000 | 282.7 | 19.0 | 14.9x | 10/10 | 4.7 | 60.1x | 3.79 | no | 2.50 | |
| recursion | 5167 | 202.9 | 14.9 | 13.6x | 10/10 | 6.4 | 31.8x | 2.99 | no | 1.64 | 8.99 |
| method | 2000 | 841.8 | 45.2 | 18.6x | 10/10 | 6.8 | 123.7x | 9.04 | no | | |
| closure | 2000 | 477.0 | 32.3 | 14.8x | 10/10 | 10.9 | 43.8x | 6.45 | no | | |
| generator | 2000 | 318.6 | 40.4 | 7.9x | 10/10 | 28.7 | 11.1x | 8.09 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4152 ns, PHP 10 ns.
