| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |
|---|---:|---:|---:|---:|---:|
| arith | 2000 | 453.9 | 16.5 | 27.4x | 10/10 |
| concat | 2000 | 1596.6 | 107.0 | 14.9x | 10/10 |
| array_rw | 2000 | 1314.2 | 26.0 | 50.6x | 10/10 |
| array_assoc | 2000 | 1500.8 | 51.6 | 29.1x | 10/10 |
| array_foreach | 2000 | 727.5 | 21.1 | 34.5x | 10/10 |
| call | 2000 | 455.0 | 17.9 | 25.5x | 10/10 |
| recursion | 5167 | 333.3 | 15.9 | 21.0x | 10/10 |
| method | 2000 | 1257.1 | 39.3 | 32.0x | 10/10 |
| closure | 2000 | 740.6 | 28.5 | 26.0x | 10/10 |
| generator | 2000 | 495.0 | 36.6 | 13.5x | 10/10 |

One run with no work (empty): Phego 5236 ns, PHP 11 ns.
