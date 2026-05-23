package main 

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ColonyData struct {
	Rooms []Room
	Links []Link
	Start string
	End string 
	Ants int 
	Turns [][]AntMove
}

type Room struct {
	Name string
	X int 
	Y int 
}

type Link struct {
	From string
	To string 
}

type AntMove struct {
	Ant int 
	Room string
}

func parseStdin() (*ColonyData, error) {
	data := &ColonyData{}
	roomMap := map[string]bool{}

	scanner :=bufio.NewScanner(os.Stdin)
	var (
		foundAnts bool
		markStart bool
		markEnd bool 
		inTurns bool 
	)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			if foundAnts{
				inTurns= true
			}
			continue
		}
		if inTurns || strings.HasPrefix(line, "L") {
			inTurns= true
			turn := parseTurnLine(line)
			if len(turn) > 0 {
				data.Turns = append(data.Turns, turn)
			}
			continue
		}
		if line == "##start" {
			markStart = true
			continue
		}
		if line == "##end" {
			markEnd = true 
			continue 
		}
		if strings.HasPrefix(line, "#") {
			continue
		} 
		if !foundAnts {
			n, err := strconv.Atoi(line)
			if err == nil && n > 0 {
				data.Ants = n 
				foundAnts = true 
				continue 
			}
		}
		if strings.Contains(line, "-") && !strings.Contains(line, " ") {
			parts := strings.SplitN(line, "-", 2)
			if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
				if roomMap[parts[0]] && roomMap[parts[1]] {
					data.Links = append(data.Links, Link{From: parts[0], To: parts[1]})
					continue
				}
			}
		}

		parts := strings.Fields(line)
		if len(parts) == 3 {
			x, err1 := strconv.Atoi(parts[1])
			y, err2 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil && !strings.HasPrefix(parts[0], "L") && !strings.HasPrefix(parts[0], "#") {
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
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(data.Rooms) == 0 {
		return nil, fmt.Errorf("no rooms found in input")
	}
	return data, nil 
}

func parseTurnLine(line string) []AntMove {
	var moves []AntMove
	parts := strings.Fields(line)
	for _, p := range parts {
		if !strings.HasPrefix(p, "L") {
			continue
		}
		inner := p[1:]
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