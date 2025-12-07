package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"testing"
)

type EquationTest struct {
	slice         []string
	operation     string
	expectedSlice []int
	expectedOp    string
}

type MatrixTest struct {
	name             string
	matrix, expected [][]string
}

type OperationTest struct {
	name, operation string
	slice           []int
	expected        int
}

type FillZerosTest struct {
	name            string
	slice, expected []string
	size            int
}

type FilledMatrixTest struct {
	name     string
	slice    []string
	expected [][]string
}

type PodNumbersTest struct {
	name     string
	matrix   [][]string
	expected []int
}

func TestTransposeMatrix(t *testing.T) {
	cases := []MatrixTest{
		{
			name: "simple example",
			matrix: [][]string{
				{"1", "2"},
				{"3", "4"},
				{"+", "*"},
			},
			expected: [][]string{
				{"1", "3", "+"},
				{"2", "4", "*"},
			},
		},
		{
			name: "AoC example",
			matrix: [][]string{
				{"123", "328", "51", "64"},
				{"45", "64", "387", "23"},
				{"6", "98", "215", "314"},
				{"*", "+", "*", "+"},
			},
			expected: [][]string{
				{"123", "45", "6", "*"},
				{"328", "64", "98", "+"},
				{"51", "387", "215", "*"},
				{"64", "23", "314", "+"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("name: %s", tc.name), func(t *testing.T) {
			result := getTransposeMatrix(tc.matrix)
			if !reflect.DeepEqual(result, tc.expected) {
				log.Fatalf("Test: %s failed!", tc.name)
			}
		})
	}

}

func TestGetEquation(t *testing.T) {
	cases := []EquationTest{
		{
			slice:         []string{"123", "45", "6", "*"},
			operation:     "*",
			expectedSlice: []int{123, 45, 6},
			expectedOp:    "*",
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%v using operation %s", tc.slice, tc.operation), func(t *testing.T) {
			resultSlice, resultOp := getEquation(tc.slice)
			if !slices.Equal(resultSlice, tc.expectedSlice) {
				log.Fatalf("Got: %v Expected: %v\n", resultSlice, tc.expectedSlice)
			}

			if resultOp != tc.expectedOp {
				log.Fatalf("Got: %v Expected: %v\n", resultOp, tc.expectedOp)
			}
		})
	}
}

func TestOperations(t *testing.T) {
	cases := []OperationTest{
		{
			name:      "Aoc Example Multiply",
			operation: "*",
			slice:     []int{123, 45, 6},
			expected:  33210,
		},
		{
			name:      "Aoc Example Plus",
			operation: "+",
			slice:     []int{328, 64, 98},
			expected:  490,
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("Test case: %v", tc.name), func(t *testing.T) {
			result := operations[tc.operation](tc.slice)
			if result != tc.expected {
				log.Fatalf("Operations failed for test: %v\nExpected: %d Got %d\n", tc.name, tc.expected, result)
			}
		})
	}
}

func TestFillWhiteSpace(t *testing.T) {
	cases := []FillZerosTest{
		{
			name:     "simple test",
			slice:    []string{"45", "350"},
			expected: []string{"45X", "350"},
			size:     3,
		},
		{
			name:     "AoC test",
			slice:    []string{"64", "23", "314"},
			expected: []string{"64X", "23X", "314"},
			size:     3,
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("Test case: %s", tc.name), func(t *testing.T) {
			result := fillWhiteSpace(tc.slice, tc.size)
			if !slices.Equal(result, tc.expected) {
				log.Fatalf("Test: %s failed!\nExpected: %v\nGot: %v", tc.name, tc.expected, result)
			}
		})
	}
}

func TestFilledMatrix(t *testing.T) {
	cases := []FilledMatrixTest{
		{
			name:  "simple",
			slice: []string{"450", "350"},
			expected: [][]string{
				{"4", "5", "0"},
				{"3", "5", "0"},
			},
		},
		{
			name:  "AoC test",
			slice: []string{"640", "230", "314"},
			expected: [][]string{
				{"6", "4", "0"},
				{"2", "3", "0"},
				{"3", "1", "4"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("Test case: %v", tc.name), func(t *testing.T) {
			result := convertArraytoMatrix(tc.slice)
			if !reflect.DeepEqual(result, tc.expected) {
				log.Fatalf("Test case: %s failed!\n", tc.name)
			}
		})
	}
}

func TestGetPodSlice(t *testing.T) {
	cases := []PodNumbersTest{
		{
			name: "AoC example",
			matrix: [][]string{
				{"6", "4", "0"},
				{"2", "3", "0"},
				{"3", "1", "4"},
			},
			expected: []int{4, 431, 623},
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("Test case: %s", tc.name), func(t *testing.T) {
			result := getPodMatrixNumbers(tc.matrix)
			slices.Sort(result)
			if !slices.Equal(result, tc.expected) {
				log.Fatalf("Test case: %s failed!\nExpected: %v\nGot: %v", tc.name, tc.expected, result)
			}
		})
	}
}
