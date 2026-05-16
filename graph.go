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

