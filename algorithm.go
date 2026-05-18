package main

import (
	"fmt"
	"sort"
)

type edge struct {
	to  int
	rev int
	cap int
}

type flowGraph struct {
	nodes []string
	index map[string]int
	adj   [][]*edge
}

func newFlowGraph() *flowGraph {
	return &flowGraph{
		index: make(map[string]int),
	}
}

func (g*flowGraph) addNode(name string) int {
	if idx, ok := g.index[name]; ok {
		return idx
	}
	idx := len(g.nodes)
	g.nodes = append(g.nodes, name)
	g.adj = append(g.adj, nil)
	g.index[name] = idx
	return idx
}

func (g*flowGraph) addEdge(fromName, toName string, cap int) {
	u := g.addNode(fromName)
	v := g.addNode(toName)

	fwd := &edge{to: v, rev: len(g.adj[v]), cap: cap}
	bck := &edge{to: u, rev: len(g.adj[u]), cap: 0}

	g.adj[u] = append(g.adj[u], fwd)
	g.adj[v] = append(g.adj[v], bck)
}

func buildGraph(farm *Farm) (*flowGraph, int, int) {
	g := newFlowGraph()

	for _, room := range farm.Rooms {
		in := room.Name + "_in"
		out := room.Name + "_out"
		if room == farm.Start || room == farm.End {
			g.addEdge(in, out, farm.NumAnts)
		} else {
			g.addEdge(in, out, 1)
		}
	}

	seen := map[string]bool{}
	for _, room := range farm.Rooms {
		for _, nb := range room.Links {
			key := room.Name + "|" + nb.Name
			rev := nb.Name + "|" + room.Name
			if seen[key] || seen[rev] {
				continue
			}
			seen[key] = true
			g.addEdge(room.Name+"_out", nb.Name+"_in", 1)
			g.addEdge(nb.Name+"_out", room.Name+"_in", 1)
		}
 	}

	src := g.index[farm.Start.Name+"_in"]
	sink := g.index[farm.End.Name+"_out"]
	retur g, src, sink
}

func (g*flowGraph) bfs(src, sink int) ([]int, []int) {
	n        := len(g.nodes)
	prev     := make([]int, n)
	prevEdge := make([]int, n)
	for i := range prev {
		prev[i]     = -1
		prevEdge[i] = -1
	}
	prev[src] = src
	queue := []int{src}

	for len(queue) > 0 {
		u := queue[0]
		queue := queue[1:]

		for ei, e := range g.adj[u] {
			if prev[e.to] == -1 && e.cap > 0 {
				prev[e.to]   = u
				prevEdge[e.to] = ei
				queue = append(queue, e.to)
				if e.to == sink {
					return prev, prevEdge
				} 
			}
		}
	}
	return prev, prevEdge
}
