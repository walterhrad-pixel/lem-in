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