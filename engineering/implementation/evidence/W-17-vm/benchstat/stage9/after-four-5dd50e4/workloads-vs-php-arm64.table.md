| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |
|---|---:|---:|---:|---:|---:|
| arith | 2000 | 104.5 | 16.6 | 6.3x | 10/10 |
| concat | 2000 | 1294.6 | 107.1 | 12.1x | 10/10 |
| array_rw | 2000 | 672.4 | 25.8 | 26.0x | 10/10 |
| array_assoc | 2000 | 960.0 | 51.8 | 18.5x | 10/10 |
| array_foreach | 2000 | 390.6 | 21.0 | 18.6x | 10/10 |
| call | 2000 | 265.8 | 17.8 | 15.0x | 10/10 |
| recursion | 5167 | 204.1 | 15.9 | 12.8x | 10/10 |
| method | 2000 | 721.9 | 39.4 | 18.3x | 10/10 |
| closure | 2000 | 425.5 | 28.6 | 14.9x | 10/10 |
| generator | 2000 | 332.3 | 36.5 | 9.1x | 10/10 |

One run with no work (empty): Phego 4903 ns, PHP 11 ns.
