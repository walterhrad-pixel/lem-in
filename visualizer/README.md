# lem-in visualizer

A web-based visualizer for the lem-in ant farm project. Reads the output of `./lem-in` via a pipe and renders the colony and ant movements in the browser in real time.

---

## How it works

```
./lem-in ant-farm.txt | ./visualizer
```

The visualizer reads everything `./lem-in` prints to stdout, parses the rooms, tunnels, and turn-by-turn ant movements, starts a local HTTP server, opens your browser automatically, and streams each turn to the page using Server-Sent Events.

---

## Requirements

- Go 1.21 or higher
- `./lem-in` binary must be built first

---

## Build

Build `./lem-in` first from the project root:
```bash
cd ..
go build -o lem-in .
```

Then build the visualizer:
```bash
cd visualizer
go build -o visualizer .
```

---

## Usage

```bash
# from the project root
./lem-in test0.txt | ./visualizer/visualizer
```

The browser opens automatically at `http://localhost:8080`.

---

## What you see

- **Rooms** — drawn as circles positioned using their x,y coordinates from the input file
- **Tunnels** — lines connecting rooms
- **Start room** — highlighted in blue
- **End room** — highlighted in green
- **Ants** — numbered colored dots that animate through rooms turn by turn
- **HUD** — shows current turn, total turns, ant count, and how many have reached the exit
- **Done banner** — appears when all ants reach the exit

---

## File structure

| File | Responsibility |
|---|---|
| `main.go` | Entry point — wires parser, server, and browser opener |
| `parser.go` | Reads and parses stdin into colony data |
| `server.go` | HTTP handlers and SSE turn streaming |
| `renderer.go` | HTML, CSS, and JavaScript template |

---

## Notes

- The visualizer uses only the Go standard library — no external dependencies
- Room coordinates from the input file are automatically scaled to fit the browser window
- Ant colours cycle through 12 colours for colonies with more than 12 ants
- Speed of animation is 600ms per turn — adjustable in `server.go`