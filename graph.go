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
