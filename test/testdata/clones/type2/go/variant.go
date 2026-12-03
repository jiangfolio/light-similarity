package main

func Compute(limit int) int {
	acc := 0
	for idx := 1; idx <= limit; idx++ {
		if idx%2 == 0 {
			acc = acc + idx
		} else {
			acc = acc + idx*2
		}
	}
	return acc
}
