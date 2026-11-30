| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 138.1 | 21.9 | 6.3x | 10/10 | 4.4 | 31.7x | 4.37 | no | 4.97 | 15.91 |
| float | 2000 | 118.1 | 19.8 | 6.0x | 10/10 | 2.2 | 54.1x | 3.96 | no | 2.17 | 7.96 |
| concat | 2000 | 1285.8 | 111.9 | 11.5x | 10/10 | 89.2 | 14.4x | 22.38 | no | | |
| array_rw | 2000 | 671.7 | 28.4 | 23.6x | 10/10 | 7.0 | 95.9x | 5.68 | no | | |
| array_assoc | 2000 | 952.8 | 53.2 | 17.9x | 10/10 | 13.3 | 71.7x | 10.64 | no | | |
| array_foreach | 2000 | 386.7 | 23.5 | 16.5x | 10/10 | 6.0 | 64.2x | 4.70 | no | | |
| call | 2000 | 284.1 | 19.0 | 15.0x | 10/10 | 4.7 | 60.6x | 3.79 | no | 2.19 | |
| recursion | 5167 | 203.1 | 15.0 | 13.5x | 10/10 | 6.4 | 31.9x | 3.00 | no | 1.79 | 8.38 |
| method | 2000 | 878.8 | 46.3 | 19.0x | 10/10 | 6.8 | 129.8x | 9.27 | no | | |
| closure | 2000 | 485.3 | 32.2 | 15.1x | 10/10 | 10.9 | 44.5x | 6.44 | no | | |
| generator | 2000 | 323.1 | 40.1 | 8.1x | 10/10 | 28.6 | 11.3x | 8.02 | no | | |

Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4128 ns, PHP 10 ns.
