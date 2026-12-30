package solution

import "slices"

func firstMissingPositive(nums []int) int {
    maxValue := slices.Max(nums)

    first := max(maxValue + 1, 1);
    for i := range maxValue {
        if i == 0 {
            continue
        }

        if !slices.Contains(nums, i) {
            first = i
            break
        }
    }

    return first
}
