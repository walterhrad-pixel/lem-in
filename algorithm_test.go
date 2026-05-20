package main

import "testing"

func makeRoom(name string) *Room {
	return &Room{Name: name, Adjacent: make([]*Room, 0)}
}

func linkRooms(a, b *Room) {
	a.Adjacent = append(a.Adjacent, b)
	b.Adjacent = append(b.Adjacent, a)
}

func makeColony(numAnts int, start, end *Room, rooms ...*Room) *Colony {
	all := map[string]*Room{
		start.Name: start,
		end.Name:   end,
	}
	for _, r := range rooms {
		all[r.Name] = r
	}
	return &Colony{Ants: numAnts, Rooms: all, Start: start, End: end}
}

func TestSolveNoPath(t *testing.T) {
	start := makeRoom("start")
	end   := makeRoom("end")
	mid   := makeRoom("mid")
	linkRooms(start, mid)
	// end is isolated — no path exists

	_, _, err := Solve(makeColony(1, start, end, mid))
	if err == nil {
		t.Error("expected error when no path exists")
	}
}

func TestSolveSinglePath(t *testing.T) {
	start := makeRoom("start")
	end   := makeRoom("end")
	a, b  := makeRoom("a"), makeRoom("b")
	linkRooms(start, a)
	linkRooms(a, b)
	linkRooms(b, end)

	paths, queues, err := Solve(makeColony(3, start, end, a, b))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(paths))
	}
	if paths[0][0] != "start" || paths[0][len(paths[0])-1] != "end" {
		t.Error("path must begin at start and end at end")
	}
	total := 0
	for _, q := range queues {
		total += len(q)
	}
	if total != 3 {
		t.Errorf("expected 3 ants assigned, got %d", total)
	}
}

func TestSolveTwoParallelPaths(t *testing.T) {
	start := makeRoom("start")
	end   := makeRoom("end")
	a, b  := makeRoom("a"), makeRoom("b")
	linkRooms(start, a)
	linkRooms(a, end)
	linkRooms(start, b)
	linkRooms(b, end)

	paths, queues, err := Solve(makeColony(4, start, end, a, b))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 2 {
		t.Errorf("expected 2 paths, got %d", len(paths))
	}
	total := 0
	for _, q := range queues {
		total += len(q)
	}
	if total != 4 {
		t.Errorf("expected 4 ants assigned, got %d", total)
	}
}

func TestSolveOneAntUsesShortestPath(t *testing.T) {
	start := makeRoom("start")
	end   := makeRoom("end")
	a     := makeRoom("a")
	b, c  := makeRoom("b"), makeRoom("c")
	linkRooms(start, a)
	linkRooms(a, end)
	linkRooms(start, b)
	linkRooms(b, c)
	linkRooms(c, end)

	paths, _, err := Solve(makeColony(1, start, end, a, b, c))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 1 {
		t.Errorf("1 ant should only use 1 path, got %d", len(paths))
	}
	if len(paths[0]) != 3 {
		t.Errorf("1 ant should take shortest path (len 3), got len %d", len(paths[0]))
	}
}

func TestSolveAllAntsAssigned(t *testing.T) {
	start := makeRoom("start")
	end   := makeRoom("end")
	a, b  := makeRoom("a"), makeRoom("b")
	linkRooms(start, a)
	linkRooms(a, end)
	linkRooms(start, b)
	linkRooms(b, end)

	numAnts := 10
	_, queues, err := Solve(makeColony(numAnts, start, end, a, b))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	total := 0
	for _, q := range queues {
		total += len(q)
	}
	if total != numAnts {
		t.Errorf("expected all %d ants assigned, got %d", numAnts, total)
	}
}
