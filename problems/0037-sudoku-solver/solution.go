package solution

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var debug = false

func transfer2DSlice(solution [][]byte, initBoard [][]byte) {
	for i := range initBoard {
		for j := range initBoard[i] {
			if initBoard[i][j] != '.' {
				solution[i][j] = initBoard[i][j]
			}
		}
	}
}

func hasDuplicates(nums [][]byte) bool {
	for i := range nums {
		present := make([]bool, 9)

		for _, value := range nums[i] {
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

func isSolved(solution [][]byte) bool {
	for i := range solution {
		for j := range solution[i] {
			if solution[i][j] == 0 {
				return false
			}
		}
	}

	if !isValidSudoku(solution) {
		return false
	}

	return true
}

func addObvoiusValuesToSolution(solution [][]byte, potentialValues [][][]byte) {
	for i := range potentialValues {
		for j := range potentialValues[i] {
			if len(potentialValues[i][j]) == 1 {
				solution[i][j] = potentialValues[i][j][0]
				if debug {
					newval, _ := strconv.Atoi(string(potentialValues[i][j][0]))
					fmt.Println("found obvious number at X: ", j+1, " Y: ", i+1, " value: ", newval)
				}
			}
		}
	}
}

func getValuesInRow(solution [][]byte, row int) []byte {
	values := make([]byte, 0)

	for i := range solution[row] {
		if solution[row][i] != 0 {
			values = append(values, solution[row][i])
		}
	}

	return values
}

func getValuesInColumn(solution [][]byte, column int) []byte {
	values := make([]byte, 0)

	for i := range solution {
		if solution[i][column] != 0 {
			values = append(values, solution[i][column])
		}
	}

	return values
}

func getValuesInBox(solution [][]byte, row int, column int) []byte {
	values := make([]byte, 0)

	boxRow := row / 3
	boxColumn := column / 3

	boxRowMod := boxRow * 3
	boxColumnMod := boxColumn * 3

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if solution[i+boxRowMod][j+boxColumnMod] != 0 {
				values = append(values, solution[i+boxRowMod][j+boxColumnMod])
			}
		}
	}

	return values
}

func getOppositeOfValues(input []byte) []byte {
	present := make([]bool, 10) // Index 0 will be unused

	for _, value := range input {
		byteToInt, _ := strconv.Atoi(string(value))
		present[byteToInt] = true
	}

	// Get bytes that are not present
	var result []byte
	for i := byte(1); i <= 9; i++ {
		if !present[i] {
			result = append(result, byte(i+'0'))
		}
	}

	return result
}

func getPotentialValues(solution [][]byte) [][][]byte {
	potentialValues := make([][][]byte, 9)
	for i := range potentialValues {
		potentialValues[i] = make([][]byte, 9)
		for j := range potentialValues[i] {
			if solution[i][j] != 0 {
				continue
			}
			valuesItCantBe := make([]byte, 0)

			// check row
			valuesItCantBe = append(valuesItCantBe, getValuesInRow(solution, i)...)

			// check column
			valuesItCantBe = append(valuesItCantBe, getValuesInColumn(solution, j)...)

			// check 3x3 box
			valuesItCantBe = append(valuesItCantBe, getValuesInBox(solution, i, j)...)

			potentialValues[i][j] = getOppositeOfValues(valuesItCantBe)
		}
	}

	return potentialValues
}

func compare2DSlices(a, b [][]byte) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}

		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}

	return true
}

func convertByteArrayToIntArray(input []byte) []int {
	newArr := make([]int, 0)
	for _, value := range input {

		byteToInt, _ := strconv.Atoi(string(value))
		newArr = append(newArr, byteToInt)
	}

	return newArr
}

func printSolution(solution [][]byte) {
	for i := range solution {
		fmt.Println(convertByteArrayToIntArray(solution[i]))
	}
}

func printPotentialValues(potentialValues [][][]byte) {
	for i := range potentialValues {
		newArray := make([][]int, 0)
		for j := range potentialValues[i] {
			newArray = append(newArray, convertByteArrayToIntArray(potentialValues[i][j]))
		}
		fmt.Println(newArray)
	}
}

type Guess struct {
	X             int
	Y             int
	Possibilities []byte
	Solution      [][]byte
}

func (g Guess) String() string {
	return "X: " + strconv.Itoa(g.X) + "; Y: " + strconv.Itoa(g.Y) + "; Possibilities: " + strings.Trim(strings.Join(strings.Fields(fmt.Sprint(convertByteArrayToIntArray(g.Possibilities))), ", "), "[]")
}

func deepClone2DByteSlice(original [][]byte) [][]byte {
	clone := make([][]byte, len(original))

	for i, row := range original {
		clone[i] = make([]byte, len(row))
		copy(clone[i], row)
	}

	return clone
}

func findGuess(solution [][]byte, potentialValues [][][]byte) (Guess, bool) {
	for i := range potentialValues {
		for j := range potentialValues[i] {
			if len(potentialValues[i][j]) == 2 {

				return Guess{
					X:             j,
					Y:             i,
					Possibilities: potentialValues[i][j],
					Solution:      deepClone2DByteSlice(solution),
				}, false
			}
		}
	}

	return Guess{}, true

}

func cleanGuess(solution [][]byte, guesses []Guess) ([][]byte, []Guess) {
	if len(guesses) == 0 {
		return solution, guesses
	}

	lastGuess := guesses[len(guesses)-1]
	if len(lastGuess.Possibilities) > 0 {
		solution = deepClone2DByteSlice(lastGuess.Solution)
		solution[lastGuess.Y][lastGuess.X] = lastGuess.Possibilities[0]
		guesses[len(guesses)-1].Possibilities = lastGuess.Possibilities[1:]
	} else {
		guesses = guesses[:len(guesses)-1]
		return cleanGuess(solution, guesses)
	}

	return solution, guesses
}

func solveSudoku(board [][]byte) {
	solution := make([][]byte, 9)
	for i := range solution {
		solution[i] = make([]byte, 9)
	}

	transfer2DSlice(solution, board)

	guesses := make([]Guess, 0)
	prevSolution := make([][]byte, 9)
	iterations := 0
	for !isSolved(solution) {
		if debug {
			// time.Sleep(499 * time.Millisecond)
			time.Sleep(1 * time.Millisecond)
			fmt.Println("Iteration: ", iterations)
		}

		iterations++

		potentialValues := getPotentialValues(solution)
		if debug {
			printPotentialValues(potentialValues)
		}
		addObvoiusValuesToSolution(solution, potentialValues)

		if compare2DSlices(solution, prevSolution) {
			potentialValues := getPotentialValues(solution)
			guess, err := findGuess(solution, potentialValues)

			if debug {
				fmt.Println("Potential Valules")
				printPotentialValues(potentialValues)
				fmt.Println("This Guess: ", guess, " Error: ", err)
				fmt.Println("Pre guess:")
				fmt.Println("Guesses: ", guesses)
				fmt.Println("Solution:")
				printSolution(solution)
			}

			if err == false {
				solution[guess.Y][guess.X] = guess.Possibilities[0]
				guess.Possibilities = guess.Possibilities[1:]
				guesses = append(guesses, guess)
			} else {
				solution, guesses = cleanGuess(solution, guesses)
			}

			if debug {
				fmt.Println("Post guess:")
				fmt.Println("Guesses: ", guesses)
				fmt.Println("Solution:")
				printSolution(solution)
			}

		}

		prevSolution = deepClone2DByteSlice(solution)
	}

	if debug {
		fmt.Println("FINAL Solution:")
		printSolution(solution)
	}

	transfer2DSlice(board, solution)
}
