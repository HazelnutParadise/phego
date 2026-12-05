package runtime

// Layout probe, not for merging: only shifts the functions after it.
//
//go:noinline
func layoutPadA(x int) int {
	x = x*3 ^ 1
	x = x*5 ^ 7920
	x = x*7 ^ 15839
	x = x*9 ^ 23758
	x = x*11 ^ 31677
	x = x*13 ^ 39596
	x = x*15 ^ 47515
	return x
}
