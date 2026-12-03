package main

func SumLogic(n int) int {
	s := 0
	i := 1
	for i <= n {
		if i%2 == 0 {
			s += i
		} else {
			s += i * 2
		}
		i++
	}
	return s
}
