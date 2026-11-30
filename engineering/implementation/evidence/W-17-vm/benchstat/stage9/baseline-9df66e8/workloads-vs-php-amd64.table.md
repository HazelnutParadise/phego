| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |
|---|---:|---:|---:|---:|---:|
| arith | 2000 | 272.1 | 11.6 | 23.4x | 10/10 |
| concat | 2000 | 1089.4 | 68.0 | 16.0x | 10/10 |
| array_rw | 2000 | 701.7 | 16.6 | 42.2x | 10/10 |
| array_assoc | 2000 | 839.2 | 29.0 | 29.0x | 10/10 |
| array_foreach | 2000 | 420.4 | 13.3 | 31.7x | 10/10 |
| call | 2000 | 258.6 | 11.4 | 22.8x | 10/10 |
| recursion | 5167 | 205.9 | 9.9 | 20.8x | 10/10 |
| method | 2000 | 708.4 | 24.5 | 29.0x | 10/10 |
| closure | 2000 | 419.7 | 19.0 | 22.1x | 10/10 |
| generator | 2000 | 265.0 | 23.6 | 11.2x | 10/10 |

One run with no work (empty): Phego 4354 ns, PHP 6 ns.
