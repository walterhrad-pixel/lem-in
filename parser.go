package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Parse(filename string) (*Colony, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	defer file.Close()

	colony := &Colony{
		Rooms:    make(map[string]*Room),
		RawInput: make([]string, 0),
	}

	scanner := bufio.NewScanner(file)
	var (
		foundAnts   bool
		markedStart bool
		markedEnd   bool
	)

	for scanner.Scan() {
		line := scanner.Text()
		colony.RawInput = append(colony.RawInput, line)

		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			continue
		}

		if trimmed == "##start" {
			markedStart = true
			continue
		}

		if trimmed == "##end" {
			markedEnd = true
			continue
		}

		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		if !foundAnts {
			n, err := strconv.Atoi(trimmed)
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("ERROR: invalid data format, invalid number of ants")
			}
			colony.Ants = n
			foundAnts = true
			continue
		}

		if isValidRoom(trimmed) {
			parts := strings.Fields(trimmed)
			name := parts[0]
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])

			if _, exists := colony.Rooms[name]; exists {
				return nil, fmt.Errorf("ERROR: invalid data format, duplicate room: %s", name)
			}

			room := &Room{
				Name:     name,
				X:        x,
				Y:        y,
				Adjacent: make([]*Room, 0),
			}

			colony.Rooms[name] = room

			if markedStart {
				colony.Start = room
				markedStart = false
			} else if markedEnd {
				colony.End = room
				markedEnd = false
			}

			continue
		}

		if isValidLink(trimmed) {
			parts := strings.SplitN(trimmed, "-", 2)
			room1Name := strings.TrimSpace(parts[0])
			room2Name := strings.TrimSpace(parts[1])

			room1, exists1 := colony.Rooms[room1Name]
			room2, exists2 := colony.Rooms[room2Name]

			if !exists1 || !exists2 {
				return nil, fmt.Errorf("ERROR: invalid data format, link to unknown room")
			}

			if room1Name == room2Name {
				return nil, fmt.Errorf("ERROR: invalid data format, room linked to itself")
			}

			if hasLink(room1, room2) {
				return nil, fmt.Errorf("ERROR: invalid data format, duplicate link")
			}

			room1.Adjacent = append(room1.Adjacent, room2)
			room2.Adjacent = append(room2.Adjacent, room1)

			continue
		}

		return nil, fmt.Errorf("ERROR: invalid data format")
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}

	if err := validateColony(colony); err != nil {
		return nil, err
	}

	return colony, nil
}

func isValidRoom(line string) bool {
	if strings.HasPrefix(line, "L") || strings.HasPrefix(line, "#") {
		return false
	}
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return false
	}
	_, err1 := strconv.Atoi(parts[1])
	_, err2 := strconv.Atoi(parts[2])
	return err1 == nil && err2 == nil
}

func isValidLink(line string) bool {
	if !strings.Contains(line, "-") {
		return false
	}
	if strings.HasPrefix(line, "-") || strings.HasSuffix(line, "-") {
		return false
	}
	parts := strings.SplitN(line, "-", 2)
	room1 := strings.TrimSpace(parts[0])
	room2 := strings.TrimSpace(parts[1])
	return room1 != "" && room2 != ""
}

func hasLink(room1, room2 *Room) bool {
	for _, adj := range room1.Adjacent {
		if adj == room2 {
			return true
		}
	}
	return false
}

func validateColony(colony *Colony) error {
	if colony.Ants <= 0 {
		return fmt.Errorf("ERROR: invalid data format, invalid number of ants")
	}
	if colony.Start == nil {
		return fmt.Errorf("ERROR: invalid data format, no start room found")
	}
	if colony.End == nil {
		return fmt.Errorf("ERROR: invalid data format, no end room found")
	}
	if colony.Start == colony.End {
		return fmt.Errorf("ERROR: invalid data format, start and end are the same room")
	}
	return nil
}