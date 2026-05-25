package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ColonyData holds everything parsed from stdin
type ColonyData struct {
	Rooms []Room
	Links []Link
	Start string
	End   string
	Ants  int
	Turns [][]AntMove
}

// Room represents a single room with its coordinates
type Room struct {
	Name string
	X    int
	Y    int
}

// Link represents a tunnel between two rooms
type Link struct {
	From string
	To string 
}

type AntMove struct {
	Ant int 
	Room string
}


// parseStdin reads everything from stdin and returns a populated ColonyData
func parseStdin() (*ColonyData, error) {
	data := &ColonyData{}
	roomMap := map[string]bool{}

	// read ALL of stdin into lines first
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var (
		foundAnts bool
		markStart bool
		markEnd   bool
	)

	for _, raw := range lines {
		line := strings.TrimSpace(raw)

		// skip blank lines
		if line == "" {
			continue
		}

		// turn lines — room names can never start with L per project spec
		if strings.HasPrefix(line, "L") {
			turn := parseTurnLine(line)
			if len(turn) > 0 {
				data.Turns = append(data.Turns, turn)
			}
			continue
		}

		// special markers
		if line == "##start" {
			markStart = true
			continue
		}
		if line == "##end" {
			markEnd = true
			continue
		}

		// skip all other comments
		if strings.HasPrefix(line, "#") {
			continue
		}

		// ant count — first valid positive integer line
		if !foundAnts {
			n, err := strconv.Atoi(line)
			if err == nil && n > 0 {
				data.Ants = n
				foundAnts = true
				continue
			}
		}

		// room definition — name x y (3 fields, x and y are integers)
		parts := strings.Fields(line)
		if len(parts) == 3 {
			x, err1 := strconv.Atoi(parts[1])
			y, err2 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil &&
				!strings.HasPrefix(parts[0], "L") &&
				!strings.HasPrefix(parts[0], "#") {
				room := Room{Name: parts[0], X: x, Y: y}
				data.Rooms = append(data.Rooms, room)
				roomMap[parts[0]] = true
				if markStart {
					data.Start = parts[0]
					markStart = false
				}
				if markEnd {
					data.End = parts[0]
					markEnd = false
				}
				continue
			}
		}

		// tunnel link — name1-name2 no spaces
		if strings.Contains(line, "-") && !strings.Contains(line, " ") {
			parts := strings.SplitN(line, "-", 2)
			if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
				if roomMap[parts[0]] && roomMap[parts[1]] {
					data.Links = append(data.Links, Link{From: parts[0], To: parts[1]})
				}
			}
		}
	}

	// debug — prints to terminal not browser
	fmt.Fprintf(os.Stderr, "parsed: rooms=%d links=%d turns=%d ants=%d start=%s end=%s\n",
		len(data.Rooms), len(data.Links), len(data.Turns), data.Ants, data.Start, data.End)

	if len(data.Rooms) == 0 {
		return nil, fmt.Errorf("no rooms found in input")
	}

	return data, nil
}


// parseTurnLine parses a single turn line like "L1-roomA L2-roomB"
// into a slice of AntMove
func parseTurnLine(line string) []AntMove {
	var moves []AntMove
	parts := strings.Fields(line)
	for _, p := range parts {
		if !strings.HasPrefix(p, "L") {
			continue
		}
		inner := p[1:] // strip leading L
		idx := strings.Index(inner, "-")
		if idx == -1 {
			continue
		}
		antNum, err := strconv.Atoi(inner[:idx])
		if err != nil {
			continue
		}
		roomName := inner[idx+1:]
		moves = append(moves, AntMove{Ant: antNum, Room: roomName})
	}
	return moves
}