package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		os.Exit(1)
	}

	colony, err := Parse(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	paths, queues, err := Solve(colony)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(strings.Join(colony.RawInput, "\n"))
	fmt.Println()

	turns := Simulate(paths, queues, colony.Ants)
	for _, turn := range turns {
		fmt.Println(turn)
	}
}