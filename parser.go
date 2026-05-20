package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Parse reads a file line by line and returns a populated Colony struct or an error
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
		numAnts    int
		foundAnts  bool
		markedStart bool
		markedEnd  bool
	)

	for scanner.Scan() {
		line := scanner.Text()
		colony.RawInput = append(colony.RawInput, line)

		// Trim for processing
		trimmed := strings.TrimSpace(line)

		// Skip empty lines
		if trimmed == "" {
			continue
		}

		// Handle ##start marker
		if trimmed == "##start" {
			markedStart = true
			continue
		}

		// Handle ##end marker
		if trimmed == "##end" {
			markedEnd = true
			continue
		}

		// Skip comments
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Parse ant count (first non-comment, non-empty line)
		if !foundAnts {
			n, err := strconv.Atoi(trimmed)
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
			numAnts = n
			foundAnts = true
			continue
		}

		// Try to parse as room (name x y)
		if isValidRoom(trimmed) {
			parts := strings.Fields(trimmed)
			name := parts[0]
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])

			// Check for duplicate room names
			if _, exists := colony.Rooms[name]; exists {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}

			room := &Room{
				Name:    name,
				X:       x,
				Y:       y,
				Adjacent: make([]*Room, 0),
			}

			colony.Rooms[name] = room

			// Assign start/end rooms based on markers
			if markedStart {
				colony.Start = room
				markedStart = false
			}
			if markedEnd {
				colony.End = room
				markedEnd = false
			}

			continue
		}

		// Try to parse as link (name1-name2)
		if isValidLink(trimmed) {
			parts := strings.Split(trimmed, "-")
			room1Name := strings.TrimSpace(parts[0])
			room2Name := strings.TrimSpace(parts[1])

			// Validate both rooms exist
			room1, exists1 := colony.Rooms[room1Name]
			room2, exists2 := colony.Rooms[room2Name]

			if !exists1 || !exists2 {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}

			// Check for self-loop
			if room1Name == room2Name {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}

			// Check for duplicate link
			if hasLink(room1, room2) {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}

			// Add bidirectional link
			room1.Adjacent = append(room1.Adjacent, room2)
			room2.Adjacent = append(room2.Adjacent, room1)

			continue
		}

		// If we reach here, it's an invalid line
		return nil, fmt.Errorf("ERROR: invalid data format")
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}

	// Validate the colony
	colony.Ants = numAnts

	if err := validateColony(colony); err != nil {
		return nil, err
	}

	return colony, nil
}

// isValidRoom checks if a line is a valid room definition: "name x y"
func isValidRoom(line string) bool {
	// Cannot start with L or #
	if strings.HasPrefix(line, "L") || strings.HasPrefix(line, "#") {
		return false
	}

	parts := strings.Fields(line)
	if len(parts) != 3 {
		return false
	}

	// Check name has no spaces (already true if Fields works correctly)
	name := parts[0]
	if name == "" || strings.Contains(name, " ") {
		return false
	}

	// Check x and y are valid integers
	_, err1 := strconv.Atoi(parts[1])
	_, err2 := strconv.Atoi(parts[2])

	return err1 == nil && err2 == nil
}

// isValidLink checks if a line is a valid link definition: "name1-name2"
func isValidLink(line string) bool {
	// Must contain exactly one hyphen
	if !strings.Contains(line, "-") {
		return false
	}

	// Cannot start or end with hyphen
	if strings.HasPrefix(line, "-") || strings.HasSuffix(line, "-") {
		return false
	}

	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return false
	}

	room1 := strings.TrimSpace(parts[0])
	room2 := strings.TrimSpace(parts[1])

	return room1 != "" && room2 != ""
}

// hasLink checks if a link already exists between two rooms
func hasLink(room1, room2 *Room) bool {
	for _, adj := range room1.Adjacent {
		if adj == room2 {
			return true
		}
	}
	return false
}

// validateColony checks if the colony is valid
func validateColony(colony *Colony) error {
	// Check if ##start exists
	if colony.Start == nil {
		return fmt.Errorf("ERROR: invalid data format")
	}

	// Check if ##end exists
	if colony.End == nil {
		return fmt.Errorf("ERROR: invalid data format")
	}

	// Check if they're different
	if colony.Start == colony.End {
		return fmt.Errorf("ERROR: invalid data format")
	}

	// Check if end is reachable from start
	if !isReachable(colony.Start, colony.End) {
		return fmt.Errorf("ERROR: invalid data format")
	}

	return nil
}

// isReachable checks if destination is reachable from source using BFS
func isReachable(source, destination *Room) bool {
	if source == destination {
		return true
	}

	visited := make(map[*Room]bool)
	queue := make([]*Room, 0)
	queue = append(queue, source)
	visited[source] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range current.Adjacent {
			if neighbor == destination {
				return true
			}

			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return false
}