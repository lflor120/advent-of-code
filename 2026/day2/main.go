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

	fmt.Println(part1)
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
