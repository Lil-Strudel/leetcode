package solution

import (
	"sort"
)

func absDiffInt(x, y int) int {
	if x < y {
		return y - x
	}
	return x - y
}

func maximumGap(nums []int) int {
	maxGap := 0

	if len(nums) < 2 {
		return maxGap
	}

	sort.Ints(nums[:])

	index1 := 0
	index2 := 1

	thing := true

	for index1 != len(nums) && index2 != len(nums) {

		val := absDiffInt(nums[index1], nums[index2])

		if val > maxGap {
			maxGap = val
		}

		if thing {
			index1 = index2 + 1
		} else {
			index2 = index1 + 1
		}

		thing = !thing
	}

	return maxGap
}
