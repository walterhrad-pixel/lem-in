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

func (g *flowGraph) addNode(name string) int {
	if idx, ok := g.index[name]; ok {
		return idx
	}
	idx := len(g.nodes)
	g.nodes = append(g.nodes, name)
	g.adj = append(g.adj, nil)
	g.index[name] = idx
	return idx
}

func (g *flowGraph) addEdge(fromName, toName string, cap int) {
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

	src  := g.index[farm.Start.Name+"_in"]
	sink := g.index[farm.End.Name+"_out"]
	return g, src, sink
}

func (g *flowGraph) bfs(src, sink int) ([]int, []int) {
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
				prev[e.to]     = u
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

func (g *flowGraph) maxFlow(src, sink int) {
	for {
		prev, prevEdge := g.bfs(src, sink)
		if prev[sink] == -1 {
			break
		}
		v := sink
		for v != src {
			u  := prev[v]
			ei := prevEdge[v]
			g.adj[u][ei].cap--
			g.adj[v][g.adj[u][ei].rev].cap++
			v = u
		}
	}
}

func traceSaturatedPath(g *flowGraph, startOut, endIn int) []int {
	n    := len(g.nodes)
	prev := make([]int, n)
	for i := range prev {
		prev[i] = -1
	}
	prev[startOut] = startOut
	queue := []int{startOut}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		if u == endIn {
			var path []int
			v := endIn
			for v != startOut {
				path = append([]int{v}, path...)
				v = prev[v]
			}
			return append([]int{startOut}, path...)
		}

		for _, e := range g.adj[u] {
			if prev[e.to] == -1 && e.cap == 0 && g.adj[e.to][e.rev].cap > 0 {
				prev[e.to] = u 
				queue = append(queue, e.to)
			}
		}
	}
	return nil
}

func nodePathToRooms(g *flowGraph, nodePath []int, startName, endName string) []string {
	rooms := []string{startName}

	for _, idx := range nodePath {
		name := g.nodes[idx]
		if len(name) > 4 && name[len(name)-4:] == "_out" {
			roomName := name[:len(name)-4]
			if roomName != startName {
				rooms = append(rooms, roomName)
			}
		}
	}

	if rooms[len(rooms)-1] != endName {
		rooms = append(rooms, endName)
	}
	return rooms
}

func removePath(g *flowGraph, nodePath []int) {
	for i := 0; i < len(nodePath)-1; i++ {
		u := nodePath[i]
		v := nodePath[i+1]
		for _, e := range g.adj[u] {
			if e.to == v && e.cap == 0 && g.adj[v][e.rev].cap > 0 {
				e.cap++
				g.adj[v][e.rev].cap--
				break
			}
		}
	}
}

func extractPaths(g *flowGraph, farm *Farm) [][]string {
	startOut := g.index[farm.Start.Name+"_out"]
	endIn    := g.index[farm.End.Name+"_in"]
	
	var paths [][]string
	for {
		nodePath := traceSaturatedPath(g, startOut, endIn)
		if nodePath == nil {
		break
	}
	roomPath := nodePathToRooms(g, nodePath, farm.Start.Name, farm.End.Name)
	paths = append(paths, roomPath)
	removePath(g, nodePath)
	}
	return paths
}

func calcTurns(paths [][]string, numAnts int) int {
	finishTimes := make([]int, len(paths))
	for i, p := range paths {
		finishTimes[i] = len(p) - 1
	}
	for ant := 0; ant < numAnts; ant++ {
		best := 0
		for p := 1; p < len(paths); p++ {
			if finishTimes[p] < finishTimes[best] {
				best = p
			}
		}
		finishTimes[best]++
	}
	max := 0
	for _, t := range finishTimes {
		if t > max {
			max = t
		}
	}
	return max
}

func selectBestPaths(paths [][]string, numAnts int) [][]string {
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	bestTurns := -1
	bestK     := 1
	for k := 1; k <= len(paths); k++ {
		turns := calcTurns(paths[:k], numAnts)
		if bestTurns == -1 || turns < bestTurns {
			bestTurns = turns
			bestK     = k
		}
	}
	return paths[:bestK]
}

func assignAnts(paths [][]string, numAnts int) [][]int {
	queues      := make([][]int, len(paths))  
	finishTimes := make([]int, len(paths))
	for i, p := range paths {
		finishTimes[i] = len(p) -1
	}
	for ant := 1; ant <= numAnts; ant++ {
		best := 0
		for p := 1; p < len(paths); p++ {
			if finishTimes[p] < finishTimes[best] {
				best = p 
			}
		}
		queues[best] = append(queues[best], ant)
		finishTimes[best]++
	}
	return queues
}

func Solve(farm *Farm) ([][]string, [][]int, error) {
	g, src, sink := buildGraph(farm)
	g.maxFlow(src, sink)

	paths := extractPaths(g, farm)
	if len(paths) == 0 {
		return nil, nil, fmt.Errorf("Error: invalid data format, no path between ##start and ##end")
	}
	paths = selectBestPaths(paths, farm.NumAnts)
	queues := assignAnts(paths, farm.NumAnts)
	return paths, queues, nil
}
