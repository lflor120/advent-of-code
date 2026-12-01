package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ID struct {
	id   int
	freq int
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}

	idFreq := make(map[int]int)
	for field := range strings.FieldsSeq(string(f)) {
		id, err := strconv.Atoi(field)
		if err != nil {
			log.Fatal(err)
		}
		idFreq[id]++
	}

	ids := make([]ID, 0)
	for id, freq := range idFreq {
		ids = append(ids, ID{id: id, freq: freq})
	}

	slices.SortFunc(ids, func(a, b ID) int {
		return cmp.Compare(a.freq, b.freq)
	})

	n := len(ids)
	part1 := 1
	for i := n - 1; i > n-4; i-- {
		part1 *= ids[i].id
	}
	fmt.Printf("part1 answer: %d\n", part1)

	part2 := 1
	for i := range 3 {
		part2 *= ids[i].id
	}
	fmt.Printf("part2 answer: %d\n", part2)
}
