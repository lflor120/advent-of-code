package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	fmt.Println("day 2")
	f, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	cll := NewCircularLL("roygbv")
	waypoints := strings.TrimSpace(string(f))
	part1 := cll.WaypointDistance(waypoints)

	sortedWaypoints, err := sortByFurthestColor(waypoints)
	if err != nil {
		log.Fatal(err)
	}
	part2 := cll.WaypointDistance(sortedWaypoints)

	fmt.Println(part1)
	fmt.Println(part2)
}

type Node struct {
	Color rune
	Next  *Node
}

type CircularLL struct {
	head *Node
}

// creates a circular linked list by breaking up the passed string
// possibly better design would be functional options pattern and doing
// NewCircularLL().FromString("hello")
// but time is of the essence
func NewCircularLL(stream string) *CircularLL {
	head := &Node{Color: rune(stream[0])}
	trav := head
	for _, c := range stream[1:] {
		trav.Next = &Node{Color: rune(c)}
		trav = trav.Next
	}
	trav.Next = head
	return &CircularLL{
		head: head,
	}
}

func (c *CircularLL) WaypointDistance(wps string) int {
	distance := 0
	trav := c.head
	for _, c := range wps {
		currDist := 0
		if trav.Color == c {
			trav = trav.Next
			currDist++
		}
		for trav.Color != c {
			currDist++
			trav = trav.Next
		}
		distance += currDist
	}
	return distance
}

// receives a string of waypoints and returns  a modified string sorted by furthest color
func sortByFurthestColor(wps string) (string, error) {
	avail := make(map[rune]int)
	for _, c := range wps {
		avail[c]++
	}

	var sorted strings.Builder
	curr := 'r'
	for range len(wps) {
		next, err := getFurthesetColor(curr, avail)
		if err != nil {
			return "", err
		}
		sorted.WriteRune(next)
		curr = next
	}
	return sorted.String(), nil
}

// the furthest color will always be itself, then the one right behind it
// hardcode shame, i know
var furthestColors = map[rune][]rune{
	'r': {'r', 'v', 'b', 'g', 'y', 'o'},
	'o': {'o', 'r', 'v', 'b', 'g', 'y'},
	'y': {'y', 'o', 'r', 'v', 'b', 'g'},
	'g': {'g', 'y', 'o', 'r', 'v', 'b'},
	'b': {'b', 'g', 'y', 'o', 'r', 'v'},
	'v': {'v', 'b', 'g', 'y', 'o', 'r'},
}

// given a map of available letters, get the furthest available letter
func getFurthesetColor(from rune, avail map[rune]int) (rune, error) {
	opts, ok := furthestColors[from]
	if !ok {
		return '?', fmt.Errorf("received an invalid color: %c", from)
	}
	for _, r := range opts {
		if count := avail[r]; count > 0 {
			avail[r]--
			return r, nil
		}
	}
	return '?', fmt.Errorf("furthestColors map must be misconfiged")
}
