package main

import "fmt"

func main() {
	fmt.Println("day 2")

	states := initStates()
	for key, dist := range states {
		fmt.Printf("%c -> %c: %d\n", key.From, key.To, dist)
	}
}

type Color rune

const (
	R Color = 'r'
	O Color = 'o'
	Y Color = 'y'
	G Color = 'g'
	B Color = 'b'
	V Color = 'v'
)

type State struct {
	From, To Color
}

type StateMachine struct {
	// store the distance for transitons between states
	states map[State]int
}

func initStates() map[State]int {
	waypoints := "roygbvroygbv"
	states := make(map[State]int)
	for i, f := range waypoints {
		for j := i + 1; j < len(waypoints)-2; j++ {
			t := waypoints[j]
			state := State{From: Color(f), To: Color(t)}
			if _, ok := states[state]; ok {
				continue
			}
			dist := j - i
			states[state] = dist
		}
	}
	return states
}
