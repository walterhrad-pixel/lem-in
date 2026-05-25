package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// helper to redirect stdin for testing
func withStdin(input string, fn func()) {
	old := os.Stdin
	r, w, _ := os.Pipe()
	os.Stdin = r
	io.WriteString(w, input)
	w.Close()
	fn()
	os.Stdin = old
}

// ---- parseTurnLine tests ----

func TestParseTurnLine_valid(t *testing.T) {
	moves := parseTurnLine("L1-roomA L2-roomB L3-roomC")
	if len(moves) != 3 {
		t.Fatalf("expected 3 moves got %d", len(moves))
	}
	if moves[0].Ant != 1 || moves[0].Room != "roomA" {
		t.Errorf("move 0: expected L1-roomA got L%d-%s", moves[0].Ant, moves[0].Room)
	}
	if moves[2].Ant != 3 || moves[2].Room != "roomC" {
		t.Errorf("move 2: expected L3-roomC got L%d-%s", moves[2].Ant, moves[2].Room)
	}
}

func TestParseTurnLine_empty(t *testing.T) {
	if len(parseTurnLine("")) != 0 {
		t.Error("empty string should return no moves")
	}
}

func TestParseTurnLine_invalidFormat(t *testing.T) {
	if len(parseTurnLine("1-roomA 2-roomB")) != 0 {
		t.Error("missing L prefix should return no moves")
	}
}

func TestParseTurnLine_largeAntNumber(t *testing.T) {
	moves := parseTurnLine("L100-exit")
	if len(moves) != 1 || moves[0].Ant != 100 || moves[0].Room != "exit" {
		t.Errorf("expected L100-exit got %v", moves)
	}
}

// ---- parseStdin tests ----

func TestParseStdin_validColony(t *testing.T) {
	input := strings.Join([]string{
		"3",
		"##start",
		"start 0 0",
		"##end",
		"end 10 0",
		"mid 5 0",
		"start-mid",
		"mid-end",
		"",
		"L1-mid",
		"L1-end L2-mid",
		"L2-end L3-mid",
		"L3-end",
	}, "\n")

	var data *ColonyData
	var err error
	withStdin(input, func() {
		data, err = parseStdin()
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Ants != 3 {
		t.Errorf("expected 3 ants got %d", data.Ants)
	}
	if data.Start != "start" || data.End != "end" {
		t.Errorf("wrong start/end: %s/%s", data.Start, data.End)
	}
	if len(data.Rooms) != 3 {
		t.Errorf("expected 3 rooms got %d", len(data.Rooms))
	}
	if len(data.Links) != 2 {
		t.Errorf("expected 2 links got %d", len(data.Links))
	}
	if len(data.Turns) != 4 {
		t.Errorf("expected 4 turns got %d", len(data.Turns))
	}
}

func TestParseStdin_empty(t *testing.T) {
	var err error
	withStdin("", func() {
		_, err = parseStdin()
	})
	if err == nil {
		t.Error("expected error for empty input got nil")
	}
}

func TestParseStdin_commentsIgnored(t *testing.T) {
	input := strings.Join([]string{
		"2",
		"##start",
		"start 0 0",
		"#this is a comment",
		"##end",
		"end 5 0",
		"#another comment",
		"start-end",
		"",
		"L1-end",
		"L2-end",
	}, "\n")

	var data *ColonyData
	withStdin(input, func() {
		data, _ = parseStdin()
	})

	if len(data.Rooms) != 2 {
		t.Errorf("expected 2 rooms got %d", len(data.Rooms))
	}
}

func TestParseStdin_roomCoordinates(t *testing.T) {
	input := strings.Join([]string{
		"1",
		"##start",
		"start 3 7",
		"##end",
		"end 15 9",
		"start-end",
		"",
		"L1-end",
	}, "\n")

	var data *ColonyData
	withStdin(input, func() {
		data, _ = parseStdin()
	})

	for _, r := range data.Rooms {
		if r.Name == "start" && (r.X != 3 || r.Y != 7) {
			t.Errorf("start coords: expected 3,7 got %d,%d", r.X, r.Y)
		}
		if r.Name == "end" && (r.X != 15 || r.Y != 9) {
			t.Errorf("end coords: expected 15,9 got %d,%d", r.X, r.Y)
		}
	}
}