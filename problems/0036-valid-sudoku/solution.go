package solution

import (
	"strconv"
)

func hasDuplicates(nums [][]byte) bool {
	for i := range nums {
		present := make([]bool, 9)

		for _, value := range nums[i] {
			if value == '.' {
				continue
			}

			byteToInt, _ := strconv.Atoi(string(value))
			if present[byteToInt-1] {
				return true
			}
			present[byteToInt-1] = true
		}
	}

	return false
}

func isValidSudoku(board [][]byte) bool {
	rows := make([][]byte, 9)
	columns := make([][]byte, 9)
	boxes := make([][]byte, 9)

	for i := range board {
		for j := range board[i] {
			rows[i] = append(rows[i], board[i][j])
			columns[j] = append(columns[j], board[i][j])
			boxIndex := (i/3)*3 + j/3
			boxes[boxIndex] = append(boxes[boxIndex], board[i][j])
		}
	}

	if hasDuplicates(rows) || hasDuplicates(columns) || hasDuplicates(boxes) {
		return false
	}

	return true
}
