| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds | PHP JIT ns/elem | Phego / PHP JIT |
|---|---:|---:|---:|---:|---:|---:|---:|
| arith | 2000 | 124.1 | 21.5 | 5.8x | 10/10 | 4.4 | 28.5x |
| float | 2000 | 526.8 | 19.3 | 27.3x | 10/10 | 2.2 | 241.7x |
| concat | 2000 | 1245.0 | 112.0 | 11.1x | 10/10 | 88.8 | 14.0x |
| array_rw | 2000 | 645.7 | 27.9 | 23.1x | 10/10 | 7.0 | 92.4x |
| array_assoc | 2000 | 924.7 | 52.0 | 17.8x | 10/10 | 13.2 | 69.8x |
| array_foreach | 2000 | 365.9 | 23.6 | 15.5x | 10/10 | 6.0 | 60.8x |
| call | 2000 | 276.0 | 18.9 | 14.6x | 10/10 | 4.7 | 58.9x |
| recursion | 5167 | 210.7 | 14.9 | 14.1x | 10/10 | 6.4 | 33.1x |
| method | 2000 | 857.8 | 44.2 | 19.4x | 10/10 | 6.8 | 126.6x |
| closure | 2000 | 508.2 | 32.3 | 15.7x | 10/10 | 10.9 | 46.6x |
| generator | 2000 | 319.9 | 40.4 | 7.9x | 10/10 | 28.7 | 11.1x |

PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.
One run with no work (empty): Phego 6267 ns, PHP 10 ns.
