package solution

func rotate(matrix [][]int) {
	length := len(matrix)

	cornerCount := length / 2
	edgeIndex := length - 1

	for y1 := 0; y1 < cornerCount; y1++ {
		for x1 := y1; x1 < edgeIndex-y1; x1++ {
			buffer := matrix[y1][x1]

			matrix[y1][x1] = matrix[edgeIndex-x1][y1]
			matrix[edgeIndex-x1][y1] = matrix[edgeIndex-y1][edgeIndex-x1]
			matrix[edgeIndex-y1][edgeIndex-x1] = matrix[x1][edgeIndex-y1]
			matrix[x1][edgeIndex-y1] = buffer
		}
	}
}
