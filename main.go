package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}

	filename := os.Args[1]

	// Parse input file
	graph, ants, err := ParseFile(filename)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	// Find paths using algorithm.go
	paths := FindAllPaths(graph)

	if len(paths) == 0 {
		fmt.Println("ERROR: no path found")
		return
	}

	// Print original file content
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Println(string(content))

	// Run simulation
	Simulate(paths, ants)
}