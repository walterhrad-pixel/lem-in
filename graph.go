package main

import (
	"fmt"
	"strings"
)

type Room struct {
	Name string
	X, Y int
	Adjacent []*Room
}

type Colony struct {
	Ants int
	Start *Room
	End *Room
	Rooms map[string]*Room
	RawInput []string
}

func BuildGraph(colony *Colony) error {
	if len(colony.Start.Adjacent) == 0 {
		return fmt.Errorf("ERROR: invaalid data format, start room has no links")
	}

	if len(colony.End.Adjacent) == 0 {
		return fmt.Errorf("ERROR: invaalid data format, end room has no links")
	}

	return nil
}	

func GetRoomNames(colony *Colony) []string {
	names := make([]string, 0, len(colony.Rooms))
	for name := range colony.Rooms {
		names = append(names, name)
	}
	return names
}

func Getneighbours(room *Room) []string {
	neighbours := make([]string, 0, len(room.Adjacent))
	for _, r := range room.Adjacent {
		neighbours = append(neighbours, r.Name)
	}
	return neighbours
}

func Printoutput(colony *Colony, turns []string) {
	for _, line := range colony.RawInput {
		fmt.Println(line)
	}
	fmt.Println()
	for _, turn := range turns {
		fmt.Println(turn)
	}
}

func FormatMove(ant int, room string) string {
	return fmt.Sprintf("L%d-%s", ant, room)
}

func FormatTurn(moves []string) string {
	return strings.Join(moves, " ")
}

