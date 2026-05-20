package main

import (
	"fmt"
	"strings"
	"sort"
)

func Simulate(paths [][]string, queues [][]int, numAnts int) []string {
	antPath := make([]int, numAnts+1)
	antPos  := make([]int, numAnts+1)
	antDone := make([]bool, numAnts+1)

	for i := 1; i <= numAnts; i++ {
		antPos[i] = -1
	}

	for p, queue := range queues {
		for _, antID := range queue {
			antPath[antID] = p
		}
	}

	pathHead  := make([]int, len(paths))
	occupancy := map[string]bool{}

	var moves []string
	doneCount := 0

	for doneCount < numAnts {
		var turnMoves []string
		claimed := map[string]bool{}

		type antInfo struct{ id, pos int }
		var active []antInfo

		for id := 1; id <= numAnts; id++ {
			if !antDone[id] && antPos[id] >= 0 {
				active = append(active, antInfo{id, antPos[id]})
			}
		}

		sort.Slice(active, func(i, j int) bool {
			return active[i].pos > active[j].pos
		})

		for _, a := range active {
			id      := a.id
			p       := antPath[id]
			path    := paths[p]
			nextPos := antPos[id] + 1

			if nextPos >= len(path) {
				continue
			}

			nextRoom := path[nextPos]
			isEnd    := nextPos == len(path)-1

			if isEnd || (!occupancy[nextRoom] && !claimed[nextRoom]) {
				if antPos[id] > 0 {
					occupancy[path[antPos[id]]] = false
				}

				antPos[id] = nextPos

				if isEnd {
					antDone[id] = true
					doneCount++
				} else {
					occupancy[nextRoom] = true
					claimed[nextRoom]   = true
				}

				turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", id, nextRoom))
			}
		}

		for p := 0; p < len(paths); p++ {
			if pathHead[p] >= len(queues[p]) {
				continue
			}

			path      := paths[p]
			firstRoom := path[1]
			isEnd     := len(path) == 2

			if isEnd || (!occupancy[firstRoom] && !claimed[firstRoom]) {
				antID := queues[p][pathHead[p]]

				if antPos[antID] != -1 {
					continue
				}

				pathHead[p]++
				antPos[antID] = 1

				if isEnd {
					antDone[antID] = true
					doneCount++
				} else {
					occupancy[firstRoom] = true
					claimed[firstRoom]   = true
				}

				turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", antID, firstRoom))
			}
		}

		sort.Slice(turnMoves, func(i, j int) bool {
			var ai, aj int
			fmt.Sscanf(turnMoves[i][1:], "%d", &ai)
			fmt.Sscanf(turnMoves[j][1:], "%d", &aj)
			return ai < aj
		})

		if len(turnMoves) > 0 {
			moves = append(moves, strings.Join(turnMoves, " "))
		}
	}

	return moves
}