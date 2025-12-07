package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// idea: not too hard, just gotta do some matrix manipulation stuff
// store a map like this map[col] = operation (*, +, etc)
// can use table driven dev to handle operations
// BETTER idea: rotate the string matrix and get the operation from the end
// after that just go row by row calculating
var operations = map[string]func([]int) int{
	"+": func(slice []int) int {
		total := 0
		for _, number := range slice {
			total += number
		}
		return total
	},
	"*": func(slice []int) int {
		total := 1
		for _, number := range slice {
			total *= number
		}
		return total
	},
}

func main() {
	fmt.Println("Day 6, 2025!")
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalf("Failed to read file! err: %v", err)
	}

	matrix := getStringMatrix(string(file), "\n")
	transposedMatrix := getTransposeMatrix(matrix)

	solutionOne := Calculate(transposedMatrix, false)
	fmt.Printf("Solution one: %d\n", solutionOne)
	fmt.Println("===============================")

	solutionTwo := Calculate(transposedMatrix, true)
	fmt.Printf("Solution two: %d\n", solutionTwo)
}

// has to be a string since we have both numbers and symbols
func getStringMatrix(fileContents string, sep string) [][]string {
	matrix := make([][]string, 0)

	for _, line := range strings.Split(fileContents, sep) {
		row := make([]string, 0)
		for _, num := range strings.Fields(line) {
			row = append(row, num)
		}
		matrix = append(matrix, row)
	}
	return matrix
}

func getStringSpacedMatrix(fileContents string) {
	// idea: first get the largest num

	// iterate through the matrix and get every len(largest_num)
}

func getTransposeMatrix(matrix [][]string) [][]string {
	maxRow := len(matrix)
	maxCol := len(matrix[0])

	transposedMatrix := make([][]string, 0)
	for row := range maxCol {
		transposedRow := make([]string, 0)
		for col := range maxRow {
			transposedRow = append(transposedRow, matrix[col][row])
		}
		transposedMatrix = append(transposedMatrix, transposedRow)
	}
	return transposedMatrix
}

func getEquation(matrixRow []string) ([]int, string) {
	rowIntSlice := make([]int, 0)
	for _, row := range matrixRow[:len(matrixRow)-1] {
		rowInt, err := strconv.Atoi(row)
		if err != nil {
			log.Fatalf("Failed to convert %v to int!", rowInt)
		}
		rowIntSlice = append(rowIntSlice, rowInt)
	}

	operation := matrixRow[len(matrixRow)-1]
	return rowIntSlice, operation
}

// matrix should be transposed already
func Calculate(matrix [][]string, part2 bool) int {
	total := 0
	for _, row := range matrix {
		rowSlice, operation := getEquation(row)
		if part2 {
			rowSlice = getPodSlice(rowSlice)
		}
		fmt.Printf("Calculating: %v\nOperation: %s\n\n", rowSlice, operation)
		result := operations[operation](rowSlice)
		total += result
	}
	return total
}

func getPodSlice(slice []int) []int {
	// converts the regular slice of ints
	// to the "Cephalopod" math format
	sliceStr := make([]string, 0)
	maxStrLen := 0
	for _, num := range slice {
		numStr := strconv.Itoa(num)
		maxStrLen = max(maxStrLen, len(numStr))
		sliceStr = append(sliceStr, numStr)
	}

	// fill numbers with 0 whitespace so all nums are same length
	filledSlice := fillWhiteSpace(sliceStr, maxStrLen)
	filledMatrix := convertArraytoMatrix(filledSlice)
	podNumbers := getPodMatrixNumbers(filledMatrix)
	return podNumbers
}

func fillWhiteSpace(slice []string, size int) []string {
	filledSlice := make([]string, 0)
	for _, str := range slice {
		need := size - len(str)
		filled := str + strings.Repeat("X", need)
		filledSlice = append(filledSlice, filled)
	}
	return filledSlice
}

func convertArraytoMatrix(slice []string) [][]string {
	matrix := make([][]string, len(slice))
	for i, num := range slice {
		rowSlice := make([]string, len(num))
		// fmt.Printf("Adding row: %v\nLen: %d\nFor num: %v\n", rowSlice, len(num), num)
		matrix[i] = rowSlice
	}
	// fmt.Println(matrix)

	for row, num := range slice {
		for col := range len(num) {
			matrix[row][col] = string(num[col])
		}
	}
	return matrix
}

func getPodMatrixNumbers(matrix [][]string) []int {
	transposedMatrix := getTransposeMatrix(matrix)
	podSlice := make([]int, 0)
	for _, row := range transposedMatrix {
		rowStr := strings.Join(row, "")
		cleanRowStr := strings.ReplaceAll(rowStr, "X", "")
		rowNum, err := strconv.Atoi(cleanRowStr)
		if err != nil {
			log.Fatalf("Failed to convert %v to int!\n", rowStr)
		}
		podSlice = append(podSlice, rowNum)
	}
	return podSlice
}
