package main

// spacing only
func SumLogic(n int) int {
	s := 0
	for i := 1; i <= n; i++ {
		if i%2 == 0 {
			s = s + i
		} else {
			s = s + i*2
		}
	}
	return s
}
