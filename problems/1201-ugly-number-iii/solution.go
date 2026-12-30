package solution

func nthUglyNumber(n int, a int, b int, c int) int {
	nCount := 0
	uglyNumber := 0

	count := 1
	for n > nCount {
		if count%a == 0 || count%b == 0 || count%c == 0 {
			nCount++
		}

		if nCount == n {
			uglyNumber = count
		}

		count++
	}

	return uglyNumber
}
