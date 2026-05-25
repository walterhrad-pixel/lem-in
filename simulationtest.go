package main

import (
	"fmt"
	"strings"
	"testing"
)

// ---- helpers ----

// antReachesEnd checks if a given ant number reaches the end room
func antReachesEnd(turns []string, antID int, endRoom string) bool {
	target := fmt.Sprintf("L%d-%s", antID, endRoom)
	for _, turn := range turns {
		if strings.Contains(turn, target) {
			return true
		}
	}
	return false
}

// ---- single path tests ----

func TestSimulate_singleAntSinglePath(t *testing.T) {
	paths  := [][]string{{"start", "mid", "end"}}
	queues := [][]int{{1}}
	turns  := Simulate(paths, queues, 1)

	if len(turns) != 2 {
		t.Errorf("expected 2 turns got %d", len(turns))
	}
	if turns[0] != "L1-mid" {
		t.Errorf("turn 1: expected L1-mid got %s", turns[0])
	}
	if turns[1] != "L1-end" {
		t.Errorf("turn 2: expected L1-end got %s", turns[1])
	}
}

func TestSimulate_multipleAntsSinglePath(t *testing.T) {
	paths  := [][]string{{"start", "mid", "end"}}
	queues := [][]int{{1, 2, 3}}
	turns  := Simulate(paths, queues, 3)

		// 3 ants on path of length 3 — takes 4 turns
	if len(turns) != 4 {
		t.Errorf("expected 4 turns got %d", len(turns))
	}
	for i := 1; i <= 3; i++ {
		if !antReachesEnd(turns, i, "end") {
			t.Errorf("ant %d never reached end", i)
		}
	}
}

// ---- multiple path tests ----

func TestSimulate_twoParallelPaths(t *testing.T) {
	paths := [][]string{
		{"start", "a", "end"},
		{"start", "b", "end"},
	}
	queues := [][]int{{1}, {2}}
	turns  := Simulate(paths, queues, 2)

	// 2 ants on 2 parallel paths of length 2 — takes 2 turns
	if len(turns) != 2 {
		t.Errorf("expected 2 turns got %d", len(turns))
	}
}

func TestSimulate_allAntsReachEnd(t *testing.T) {
	paths := [][]string{
		{"start", "a", "d", "end"},
		{"start", "b", "e", "end"},
	}
	queues := [][]int{{1, 3, 5}, {2, 4, 6}}
	turns  := Simulate(paths, queues, 6)

	for i := 1; i <= 6; i++ {
		if !antReachesEnd(turns, i, "end") {
			t.Errorf("ant %d never reached end", i)
		}
	}
}

// ---- no collision tests ----

func TestSimulate_noRoomCollisions(t *testing.T) {
	paths := [][]string{
		{"start", "a", "b", "end"},
		{"start", "c", "d", "end"},
	}
	queues := [][]int{{1, 2}, {3, 4}}
	turns  := Simulate(paths, queues, 4)

	for _, turn := range turns {
		roomCount := map[string]int{}
		for _, move := range strings.Fields(turn) {
			parts := strings.SplitN(move[1:], "-", 2)
			if len(parts) == 2 {
				room := parts[1]
				if room != "end" {
					roomCount[room]++
					if roomCount[room] > 1 {
						t.Errorf("collision in room %s on turn: %s", room, turn)
					}
				}
			}
		}
	}
}

// ---- turn format tests ----

func TestSimulate_turnsSortedByAntID(t *testing.T) {
	paths := [][]string{
		{"start", "a", "end"},
		{"start", "b", "end"},
	}
	queues := [][]int{{2}, {1}}
	turns  := Simulate(paths, queues, 2)

	if len(turns) > 0 {
		moves := strings.Fields(turns[0])
		if len(moves) == 2 && !strings.HasPrefix(moves[0], "L1") {
			t.Errorf("expected L1 first in turn got %s", moves[0])
		}
	}
}

func TestSimulate_emptyTurnsNotIncluded(t *testing.T) {
	paths  := [][]string{{"start", "end"}}
	queues := [][]int{{1}}
	turns  := Simulate(paths, queues, 1)

	for _, turn := range turns {
		if strings.TrimSpace(turn) == "" {
			t.Error("empty turn found in output")
		}
	}
}

// ---- direct path test ----

func TestSimulate_directPath(t *testing.T) {
	// start connects directly to end
	paths  := [][]string{{"start", "end"}}
	queues := [][]int{{1, 2}}
	turns  := Simulate(paths, queues, 2)

	if len(turns) != 2 {
		t.Errorf("expected 2 turns got %d", len(turns))
	}
}