| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |
|---|---:|---:|---:|---:|---:|
| arith | 2000 | 85.7 | 11.6 | 7.4x | 10/10 |
| concat | 2000 | 901.5 | 68.0 | 13.3x | 10/10 |
| array_rw | 2000 | 372.1 | 16.5 | 22.5x | 10/10 |
| array_assoc | 2000 | 526.7 | 28.6 | 18.4x | 10/10 |
| array_foreach | 2000 | 222.6 | 13.1 | 17.0x | 10/10 |
| call | 2000 | 171.1 | 11.3 | 15.1x | 10/10 |
| recursion | 5167 | 135.3 | 9.9 | 13.7x | 10/10 |
| method | 2000 | 436.2 | 24.4 | 17.9x | 10/10 |
| closure | 2000 | 265.6 | 18.9 | 14.0x | 10/10 |
| generator | 2000 | 192.1 | 23.6 | 8.2x | 10/10 |

One run with no work (empty): Phego 4222 ns, PHP 6 ns.
