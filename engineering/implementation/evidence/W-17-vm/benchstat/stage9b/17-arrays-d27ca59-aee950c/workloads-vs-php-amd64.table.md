| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 59.2 | 22.3 | 2.7x | 10/10 | 4.4 | 13.6x | 4.47 | no | 4.97 | 16.41 |
| float | 2000 | 63.2 | 19.3 | 3.3x | 10/10 | 2.2 | 29.0x | 3.86 | no | 2.17 | 7.96 |
| concat | 2000 | 787.7 | 111.9 | 7.0x | 10/10 | 89.1 | 8.8x | 22.37 | no | | |
| array_rw | 2000 | 215.2 | 28.2 | 7.6x | 10/10 | 7.0 | 30.7x | 5.64 | no | | |
| array_assoc | 2000 | 683.2 | 52.1 | 13.1x | 10/10 | 13.3 | 51.5x | 10.42 | no | | |
| array_foreach | 2000 | 227.1 | 23.6 | 9.6x | 10/10 | 6.0 | 37.9x | 4.72 | no | | |
| call | 2000 | 208.1 | 19.0 | 11.0x | 10/10 | 4.7 | 44.2x | 3.79 | no | 2.19 | |
| recursion | 5167 | 163.6 | 15.0 | 10.9x | 10/10 | 6.4 | 25.7x | 2.99 | no | 1.78 | 8.53 |
| method | 2000 | 606.2 | 46.5 | 13.1x | 10/10 | 6.8 | 89.4x | 9.29 | no | | |
| closure | 2000 | 416.3 | 32.3 | 12.9x | 10/10 | 10.9 | 38.1x | 6.46 | no | | |
| generator | 2000 | 332.8 | 40.4 | 8.2x | 10/10 | 28.8 | 11.5x | 8.07 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4115 ns, PHP 10 ns.
