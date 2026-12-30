package solution

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func getArea(heights []int, pos1, pos2 int) int {
	x := abs(pos2 - pos1)
	y := min(heights[pos1], heights[pos2])

	return x * y
}

func maxArea(heights []int) int {
	leftPos := 0
	rightPos := len(heights) - 1

	biggestArea := getArea(heights, leftPos, rightPos)

	for leftPos != rightPos {
		if heights[leftPos] <= heights[rightPos] {
			leftPos++
		} else {
			rightPos--
		}

		newArea := getArea(heights, leftPos, rightPos)

		if newArea > biggestArea {
			biggestArea = newArea
		}

	}

	return biggestArea
}
