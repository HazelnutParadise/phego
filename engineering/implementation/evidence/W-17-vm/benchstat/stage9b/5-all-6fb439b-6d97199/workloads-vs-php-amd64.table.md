| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT | target ns/elem | met | Go native ns/elem | ideal interpreter ns/elem |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|
| arith | 2000 | 61.6 | 22.0 | 2.8x | 10/10 | 4.4 | 14.1x | 4.40 | no | 4.97 | 15.88 |
| float | 2000 | 63.9 | 18.8 | 3.4x | 10/10 | 2.2 | 29.3x | 3.76 | no | 2.17 | 7.95 |
| concat | 2000 | 1265.3 | 111.0 | 11.4x | 10/10 | 89.3 | 14.2x | 22.21 | no | | |
| array_rw | 2000 | 261.5 | 28.2 | 9.3x | 10/10 | 7.0 | 37.5x | 5.63 | no | | |
| array_assoc | 2000 | 701.0 | 52.3 | 13.4x | 10/10 | 13.4 | 52.4x | 10.46 | no | | |
| array_foreach | 2000 | 231.3 | 23.5 | 9.8x | 10/10 | 6.0 | 38.5x | 4.70 | no | | |
| call | 2000 | 260.3 | 18.9 | 13.8x | 10/10 | 4.7 | 55.2x | 3.78 | no | 2.19 | |
| recursion | 5167 | 215.1 | 15.0 | 14.3x | 10/10 | 6.4 | 33.6x | 3.01 | no | 1.79 | 8.58 |
| method | 2000 | 792.7 | 44.9 | 17.7x | 10/10 | 6.8 | 116.7x | 8.98 | no | | |
| closure | 2000 | 473.2 | 32.3 | 14.6x | 10/10 | 10.9 | 43.4x | 6.47 | no | | |
| generator | 2000 | 358.6 | 40.9 | 8.8x | 10/10 | 28.8 | 12.5x | 8.18 | no | | |

A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.
Target: Phego at most 0.2 times php -n on every workload. Not met: arith, float, concat, array_rw, array_assoc, array_foreach, call, recursion, method, closure, generator.
PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4259 ns, PHP 10 ns.
