package main

import (
	"os"
	"testing"
)

// ---- helper ----

// writeTemp creates a temporary file with given content and returns its path
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "parser_test_*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	f.WriteString(content)
	f.Close()
	return f.Name()
}

// ---- Parse() tests ----

func TestParse_validFile(t *testing.T) {
	content := "3\n##start\nstart 0 0\n##end\nend 10 0\nmid 5 0\nstart-mid\nmid-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	colony, err := Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if colony.Ants != 3 {
		t.Errorf("expected 3 ants got %d", colony.Ants)
	}
	if colony.Start == nil || colony.Start.Name != "start" {
		t.Errorf("expected start room 'start'")
	}
	if colony.End == nil || colony.End.Name != "end" {
		t.Errorf("expected end room 'end'")
	}
	if len(colony.Rooms) != 3 {
		t.Errorf("expected 3 rooms got %d", len(colony.Rooms))
	}
}

func TestParse_fileNotFound(t *testing.T) {
	_, err := Parse("nonexistent_file.txt")
	if err == nil {
		t.Error("expected error for missing file got nil")
	}
}

func TestParse_invalidAntCount(t *testing.T) {
	content := "0\n##start\nstart 0 0\n##end\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for zero ants got nil")
	}
}

func TestParse_negativeAntCount(t *testing.T) {
	content := "-5\n##start\nstart 0 0\n##end\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for negative ants got nil")
	}
}

func TestParse_duplicateRoom(t *testing.T) {
	content := "3\n##start\nstart 0 0\nstart 1 1\n##end\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for duplicate room got nil")
	}
}

func TestParse_unknownTunnel(t *testing.T) {
	content := "3\n##start\nstart 0 0\n##end\nend 5 0\nstart-unknown\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for unknown tunnel room got nil")
	}
}

func TestParse_selfLoop(t *testing.T) {
	content := "3\n##start\nstart 0 0\n##end\nend 5 0\nstart-start\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for self loop got nil")
	}
}

func TestParse_missingStart(t *testing.T) {
	content := "3\nstart 0 0\n##end\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for missing ##start got nil")
	}
}

func TestParse_missingEnd(t *testing.T) {
	content := "3\n##start\nstart 0 0\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	_, err := Parse(path)
	if err == nil {
		t.Error("expected error for missing ##end got nil")
	}
}

func TestParse_commentsIgnored(t *testing.T) {
	content := "2\n##start\nstart 0 0\n#comment\n##end\nend 5 0\nstart-end\n"
	path := writeTemp(t, content)
	defer os.Remove(path)

	colony, err := Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(colony.Rooms) != 2 {
		t.Errorf("expected 2 rooms got %d", len(colony.Rooms))
	}
}

// ---- isValidRoom() tests ----

func TestIsValidRoom_valid(t *testing.T) {
	if !isValidRoom("room1 3 5") {
		t.Error("expected valid room")
	}
}

func TestIsValidRoom_startsWithL(t *testing.T) {
	if isValidRoom("L1 3 5") {
		t.Error("room starting with L should be invalid")
	}
}

func TestIsValidRoom_startsWithHash(t *testing.T) {
	if isValidRoom("#room 3 5") {
		t.Error("room starting with # should be invalid")
	}
}

func TestIsValidRoom_wrongFieldCount(t *testing.T) {
	if isValidRoom("room1 3") {
		t.Error("room with only 2 fields should be invalid")
	}
}

func TestIsValidRoom_nonIntegerCoords(t *testing.T) {
	if isValidRoom("room1 abc 5") {
		t.Error("room with non-integer coords should be invalid")
	}
}

// ---- isValidLink() tests ----

func TestIsValidLink_valid(t *testing.T) {
	if !isValidLink("room1-room2") {
		t.Error("expected valid link")
	}
}

func TestIsValidLink_noHyphen(t *testing.T) {
	if isValidLink("room1room2") {
		t.Error("link without hyphen should be invalid")
	}
}

func TestIsValidLink_startsWithHyphen(t *testing.T) {
	if isValidLink("-room2") {
		t.Error("link starting with hyphen should be invalid")
	}
}

func TestIsValidLink_endsWithHyphen(t *testing.T) {
	if isValidLink("room1-") {
		t.Error("link ending with hyphen should be invalid")
	}
}

// ---- hasLink() tests ----

func TestHasLink_exists(t *testing.T) {
	r2 := &Room{Name: "r2"}
	r1 := &Room{Name: "r1", Adjacent: []*Room{r2}}
	if !hasLink(r1, r2) {
		t.Error("expected link to exist")
	}
}

func TestHasLink_notExists(t *testing.T) {
	r1 := &Room{Name: "r1", Adjacent: []*Room{}}
	r2 := &Room{Name: "r2"}
	if hasLink(r1, r2) {
		t.Error("expected no link")
	}
}

// ---- validateColony() tests ----

func TestValidateColony_valid(t *testing.T) {
	start := &Room{Name: "start"}
	end   := &Room{Name: "end"}
	start.Adjacent = []*Room{end}
	end.Adjacent   = []*Room{start}
	colony := &Colony{
		Ants:  3,
		Start: start,
		End:   end,
		Rooms: map[string]*Room{"start": start, "end": end},
	}
	if err := validateColony(colony); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateColony_missingStart(t *testing.T) {
	colony := &Colony{Ants: 3, Start: nil, End: &Room{Name: "end"}}
	if err := validateColony(colony); err == nil {
		t.Error("expected error for nil start")
	}
}

func TestValidateColony_missingEnd(t *testing.T) {
	colony := &Colony{Ants: 3, Start: &Room{Name: "start"}, End: nil}
	if err := validateColony(colony); err == nil {
		t.Error("expected error for nil end")
	}
}

func TestValidateColony_zeroAnts(t *testing.T) {
	colony := &Colony{Ants: 0, Start: &Room{Name: "start"}, End: &Room{Name: "end"}}
	if err := validateColony(colony); err == nil {
		t.Error("expected error for zero ants")
	}
}

func TestValidateColony_sameStartEnd(t *testing.T) {
	room   := &Room{Name: "same"}
	colony := &Colony{Ants: 3, Start: room, End: room}
	if err := validateColony(colony); err == nil {
		t.Error("expected error when start and end are the same room")
	}
}