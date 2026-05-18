package simulation

import (
	"fmt"
	"strings"
)

type Room struct {
	Name string
}

func Simulate(paths [][]*Room, ants int) {
	if len(paths) == 0 {
		fmt.Println("ERROR: no path found")
		return
	}

	antPaths := assignAnts(paths, ants)

	type Ant struct {
		ID   int
		Pos  int
		Path []*Room
	}

	var active []*Ant
	nextAnt := 1

	for {
		var moves []string

		// Move existing ants
		for _, ant := range active {
			if ant.Pos < len(ant.Path)-1 {
				ant.Pos++

				room := ant.Path[ant.Pos]

				moves = append(
					moves,
					fmt.Sprintf("L%d-%s", ant.ID, room.Name),
				)
			}
		}

		// Launch new ants
		if nextAnt <= ants {
			path := antPaths[nextAnt-1]

			ant := &Ant{
				ID:   nextAnt,
				Pos: 1,
				Path: path,
			}

			active = append(active, ant)

			moves = append(
				moves,
				fmt.Sprintf("L%d-%s",
					ant.ID,
					path[1].Name,
				),
			)

			nextAnt++
		}

		if len(moves) == 0 {
			break
		}

		fmt.Println(strings.Join(moves, " "))

		// Remove finished ants
		var remaining []*Ant

		for _, ant := range active {
			if ant.Pos != len(ant.Path)-1 {
				remaining = append(remaining, ant)
			}
		}

		active = remaining
	}
}

func assignAnts(paths [][]*Room, ants int) [][]*Room {
	result := make([][]*Room, ants)

	for i := 0; i < ants; i++ {
		result[i] = paths[i%len(paths)]
	}

	return result
}