| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT |
|---|---:|---:|---:|---:|---:|---:|---:|
| arith | 2000 | 102.9 | 16.6 | 6.2x | 10/10 | 4.1 | 25.2x |
| float | 2000 | 504.5 | 13.7 | 36.8x | 10/10 | 1.6 | 311.4x |
| concat | 2000 | 1306.8 | 107.1 | 12.2x | 10/10 | 65.6 | 19.9x |
| array_rw | 2000 | 670.1 | 25.8 | 25.9x | 10/10 | 7.1 | 93.8x |
| array_assoc | 2000 | 956.6 | 51.8 | 18.5x | 10/10 | 16.8 | 57.1x |
| array_foreach | 2000 | 390.9 | 21.1 | 18.6x | 10/10 | 7.6 | 51.7x |
| call | 2000 | 264.6 | 17.8 | 14.9x | 10/10 | 5.9 | 44.9x |
| recursion | 5167 | 205.6 | 15.9 | 12.9x | 10/10 | 7.4 | 27.8x |
| method | 2000 | 722.8 | 39.3 | 18.4x | 10/10 | 10.0 | 72.5x |
| closure | 2000 | 425.1 | 28.6 | 14.9x | 10/10 | 12.5 | 34.0x |
| generator | 2000 | 332.9 | 36.7 | 9.1x | 10/10 | 30.6 | 10.9x |

PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 4942 ns, PHP 11 ns.
