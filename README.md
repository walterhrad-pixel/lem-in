# lem-in

lem-in is a program that solves the ant farm problem. You give it a text file describing a colony of rooms connected by tunnels, a number of ants, and two special rooms called start and end. The program finds the fastest possible way to move all the ants from start to end and prints every move they make, turn by turn, until the last ant arrives.

The problem sounds simple on the surface. It is not. The naive approach of sending every ant down the shortest path creates a queue that is almost never optimal. Ants block each other. One ant sitting in a room means no other ant can enter that room until it leaves. One tunnel used this turn means no other ant can use that tunnel this turn. Given those constraints, the real question the program has to answer is not "what is the shortest path" but "what is the best combination of paths, and how do I distribute ants across them so the last ant arrives as early as possible."

The answer to that question comes from max flow graph theory. The simulation that follows is built to respect every movement rule exactly.

This project was built in Go using only the standard library.


## Running the program

```
go run . input.txt
```

Or build the binary first:

```
go build -o lem-in
./lem-in input.txt
```


## Input format

The input file has a specific structure. Here is a complete example taken directly from the audit:

```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

The very first line is always the number of ants. It must be a positive integer. Anything else on that line, or a value of zero or below, is an error.

Rooms are defined as three fields on one line: a name, an x coordinate, and a y coordinate. The coordinates are integers and are used only for the visualizer bonus. The name can be almost anything except it cannot start with the letter L, cannot start with the hash character, and cannot contain spaces. The reason for the L restriction is that L is the prefix used for ant identifiers in the output, so a room named L3 would create ambiguous output. The reason for the hash restriction is that lines starting with hash are comments.

The two special markers `##start` and `##end` go on the line immediately before the room they apply to. The room defined on the next line after `##start` becomes the start room. The room defined on the next line after `##end` becomes the end room. These markers are the only commands the program recognises. Any other line beginning with `##` is treated as an unknown command and ignored, which matches the spec requirement that unknown commands are ignored rather than rejected.

Tunnels are defined as `name1-name2` with no spaces. Each tunnel connects exactly two rooms. A room can have as many tunnels as needed. Two rooms cannot have more than one tunnel between them. A room cannot tunnel to itself.

Lines beginning with a single `#` are comments and are completely ignored during parsing but are still stored in the raw input so they appear in the output.

The order of sections in the file matters in a specific way. The ant count must come first. Rooms must be defined before any tunnel that references them. Beyond that, rooms and tunnels can be mixed in any order.


## Output format

The program prints the original file contents exactly as they appeared, then a blank line, then the movements:

```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1

L1-2
L1-3 L2-2
L1-1 L2-3 L3-2
L2-1 L3-3 L4-2
L3-1 L4-3
L4-1
```

Each movement token is `Lx-y` where x is the ant number and y is the name of the room the ant moved into during that turn. All movements that happen in the same turn appear on the same line separated by spaces. Each turn is exactly one line. Only ants that actually moved during a turn appear on that turn's line. If an ant is blocked and cannot move, it simply does not appear.

The example above shows 4 ants moving through a linear colony with rooms 0, 2, 3, 1 where 0 is start and 1 is end. There is only one possible path so all 4 ants queue up on it. Ant 1 enters on turn 1, ant 2 follows on turn 2, and so on, each one step behind the previous. The last ant arrives on turn 6.


## How the algorithm works

This is the core of the project. Understanding it properly requires understanding three separate problems that feed into each other: building the right kind of graph, finding the maximum number of usable paths through it, and then choosing which subset of those paths minimises the total number of turns.

### Why the shortest path is not enough

Take a colony with one path of length 2 and one path of length 9, and 10 ants to move. The shortest path alone takes 2 + 10 - 1 = 11 turns. Using both paths together takes roughly 6 turns because ants spread across both routes. But with only 2 ants, using both paths wastes one ant on a 9-step journey when both could finish in 3 turns using only the short path. The optimal choice depends on how many ants there are, how many paths exist, and how long each path is. There is no single rule that works in all cases, so the program tries every combination.

### The node splitting trick

Standard max flow algorithms work with edge capacities. Our problem has node capacities: each intermediate room holds exactly one ant. To translate node capacities into edge capacities, we use a technique called node splitting.

Every room becomes two nodes internally: `roomname_in` and `roomname_out`. These two nodes are connected by a single directed edge with capacity one. This internal edge is the bottleneck. An ant that wants to pass through a room must traverse the internal edge, consuming its capacity. No second ant can enter until the first one exits and the capacity is restored in the residual graph.

Start and end rooms are different. They can hold any number of ants simultaneously, so their internal edges get a capacity equal to the total number of ants rather than one.

Tunnels between rooms become directed edges from `roomA_out` to `roomB_in` with capacity one, added in both directions because tunnels are bidirectional. The deduplication is handled with a seen map during graph construction because the colony stores links on both rooms, and without deduplication the same tunnel would be added twice, giving it an accidental capacity of two.

The result of all this is a directed graph where the flow constraints at the graph level perfectly mirror the movement rules of the simulation.

### Edmonds-Karp max flow

With the graph built, we run Edmonds-Karp max flow from `start_in` to `end_out`. This is the Ford-Fulkerson method with one specific choice: augmenting paths are found using breadth-first search rather than depth-first search. That choice matters because BFS always finds the shortest augmenting path, which gives a polynomial time guarantee. DFS can in theory take arbitrarily long on certain graphs.

BFS in this context tracks two arrays alongside the standard visited array. The first is `prev`, which records which node led to each discovered node. The second is `prevEdge`, which records the exact edge index in that node's adjacency list that was used. Both are necessary because augmentation requires walking backward from sink to source and modifying specific edges directly. With only `prev` you would know the sequence of nodes on the path but you would have to search each node's edge list to find the right edge every time. With `prevEdge` you jump directly to it.

When a path is found, the algorithm augments it by walking backward from sink to source and for each edge doing two things: decrementing the forward capacity by one and incrementing the reverse capacity by one. The reverse edge is called the residual edge. It represents the ability to undo the flow decision made by this augmentation. A later BFS path can route flow backward along a previously used edge, which effectively reroutes the earlier path and opens up capacity elsewhere in the graph. This is not just a bookkeeping trick. It is what makes the algorithm find the globally optimal solution even when early choices look suboptimal.

The algorithm keeps finding and augmenting paths until BFS cannot reach the sink anymore. At that point every possible unit of flow has been sent, which corresponds to every node-disjoint path through the colony having been found and used. The number of augmenting paths found is the maximum number of ants that can travel from start to end simultaneously without any two of them passing through the same intermediate room on the same path.

### Why the reverse edge index matters

When we create a forward edge from node A to node B, we simultaneously create a reverse edge from B to A with capacity zero. The forward edge stores the index of the reverse edge in B's adjacency list, and the reverse edge stores the index of the forward edge in A's adjacency list. This is set before either edge is appended to the lists, because the index of an element is the length of the list at the moment before it is appended. If you set the index after appending, the length is already one too high and you get the wrong index. This is one of those small details that causes completely silent incorrect behaviour if you get it wrong.

### Extracting paths from the residual graph

After max flow finishes, the paths that ants will actually travel are encoded in the saturated edges of the residual graph. A saturated edge has its forward capacity at zero. But an edge can have capacity zero simply because it was initialised that way, which is true for every reverse edge at the start. So we use a two-condition check: the forward capacity must be zero AND the reverse capacity must be greater than zero. Together these confirm that flow actually passed through the edge rather than it just being a reverse edge that was never used.

We extract each path by running BFS from `start_out` to `end_in` following only edges that satisfy both conditions. We stop at `end_in` rather than `end_out` because the internal edge of the end room is also saturated and we do not need to cross it again. We start at `start_out` rather than `start_in` for the same reason.

Once a path is found as a sequence of node indices, we restore its flow by incrementing the forward capacity and decrementing the reverse capacity for each edge. This makes those edges invisible to the next BFS, which then finds the next distinct path. We repeat until BFS finds nothing.

The node index sequence is then converted to room names by looking at each node's name, keeping only the ones that end in `_out`, and stripping the suffix. Each `_out` node corresponds to exactly one room. The `_in` nodes are skipped because each room would otherwise appear twice. The start room appears in the path as `start_out` but we prepend the start name manually and skip it during the loop to avoid duplication. If the last room in the result is not the end room name, we append it.

### Selecting the best number of paths

Max flow gives us the maximum possible number of simultaneous paths. But as explained earlier, using all of them is not always optimal. The number of ants relative to the path lengths determines which count is best.

The paths are sorted by length, shortest first. We then try using the first one, then the first two, then the first three, all the way up to all of them. For each count we calculate the number of turns it would take by simulating greedy ant assignment. Greedy ant assignment works like this: initialise each path's finish time to its length minus one, which is the number of steps the first ant on that path needs. Then for each ant, find the path with the lowest current finish time and assign the ant to it, incrementing that path's finish time by one. After all ants are assigned, the total turns is the maximum finish time across all paths.

We pick the path count that produces the lowest total turns. Sorting paths by length before trying combinations means that when we try k paths we are always trying the k shortest available paths, which is always at least as good as any other selection of k paths.

### Assigning ants to paths

Once the winning path count is chosen, we run the same greedy assignment again but this time we record which ant ID goes to which path and in what order. Ant IDs start at one and go up to the total number of ants. The order within each path's queue matters because it determines which ant enters the path first, which determines which ant number appears on which turn line in the output. The first ant assigned to a path enters it on the first available turn. The second enters one turn later. And so on.


## How the simulation works

The simulator receives the list of paths and the ant queues produced by the algorithm and runs the movement turn by turn. It knows nothing about flow graphs or max flow. Its only job is to move ants correctly.

### State tracking

For each ant the simulator tracks three things: which path it is on, its current position index within that path, and whether it has finished. Position is stored as an index into the path array rather than a room name, which makes it easy to check whether the next room is the end room by comparing the index to the last index in the path.

All ant positions start at negative one, which means not yet dispatched. Once an ant is dispatched from start it gets position one, meaning it is in the first room after start. Position zero would be the start room itself, which is never tracked because start has no occupancy limit.

### Occupancy tracking

Two maps track room usage each turn. The occupancy map holds rooms that were occupied at the end of the previous turn. It persists between turns. The claimed map holds rooms that have been entered during the current turn. It resets to empty at the start of every turn.

An ant can move into a room only if that room appears in neither map. When an ant moves out of a room, it immediately sets that room to false in the occupancy map. This means the room is freed within the same turn it was vacated, allowing the ant directly behind to enter it in the same turn. Without this the simulation would produce correct but suboptimal results where ants maintain unnecessary gaps between them.

When an ant moves into a room, that room is marked true in both occupancy and claimed. The occupancy mark persists to the next turn. The claimed mark prevents a second ant from targeting the same room later in the same turn's processing loop.

The end room is never added to either map. Any ant whose next position is the last index of its path is allowed to move there unconditionally.

### Processing order within a turn

Each turn processes ants in two phases. First, all ants that are already in transit are moved. Second, new ants are dispatched from start.

Within the first phase, ants are sorted by position descending before processing. The ant furthest along its path moves first. This is essential. If you processed ants from back to front, an ant trying to move into a room would find it marked as occupied by the ant currently in it, even though that ant is about to leave in the same turn. Processing front to back ensures each ant clears its room before the one behind it checks whether it can enter.

Within the second phase, each path gets at most one new ant dispatched per turn. The first room of the path is checked against both maps. If it is free, the next ant in that path's queue is dispatched. The guard that checks whether the ant's position is already not negative one prevents the same ant from being dispatched twice in edge cases.

### Turn output

All moves from both phases are collected into a single slice. Before joining them into the output line they are sorted by ant ID ascending. This ensures consistent output regardless of the order in which ants happened to be processed.


## Error handling

All errors are printed to stderr and the program exits with code one. The error format follows the spec: `ERROR: invalid data format` followed by a specific description of what went wrong.

The cases the parser catches are:

- The file cannot be opened
- The first meaningful line is not a valid positive integer
- A room name starts with L or starts with hash
- A room name appears more than once in the file
- A tunnel line references a room name that has not been defined yet
- A tunnel connects a room to itself
- The same tunnel is defined more than once
- No `##start` marker and room are found
- No `##end` marker and room are found
- Start and end are the same room

The case the algorithm catches is:

- No path exists between the start room and the end room, which happens when the rooms are defined and valid but the tunnel connections do not create any route between them


## Project structure

```
lem-in/
├── main.go
├── parser.go
├── parser_test.go
├── graph.go
├── algorithm.go
├── algorithm_test.go
├── simulation.go
├── simulationtest.go
├── visualizer/
├── go.mod
└── README.md
```

## File structure and responsibilities

The project is split into five files, each with a clearly defined job.

`graph.go` contains only the two structs that every other file depends on. The Room struct has a name, x and y coordinates, and a slice of pointers to adjacent rooms. The Colony struct has the ant count, pointers to the start and end rooms, a map of all rooms by name, and a slice of the raw input lines. Nothing else lives in this file.

`parser.go` reads the input file line by line using a buffered scanner. It handles the ant count, the `##start` and `##end` markers, room definitions, tunnel definitions, and comments. Every line is appended to the raw input slice before processing so the original file can be reproduced exactly in the output. Validation happens as each element is parsed rather than in a separate pass, which means the program rejects invalid input as early as possible. A final validation step after the loop checks that the required elements, start room, end room, and a positive ant count, are all present.

`algorithm.go` contains everything related to finding the solution. It builds the node-split flow graph, runs Edmonds-Karp max flow, extracts the paths from saturated edges, selects the optimal subset of paths, and assigns ant IDs to path queues using greedy load balancing. It exports a single function called Solve that takes a Colony and returns the paths, the queues, and any error.

`simulation.go` contains the Simulate function which takes the paths and queues from Solve and produces the movement strings. It handles all the turn-by-turn occupancy logic, the furthest-first processing order, dispatching from start, and output formatting. It knows nothing about how the paths were found.

`main.go` ties everything together. It checks that exactly one argument was provided, calls Parse, calls Solve, prints the raw input joined by newlines, prints a blank line, then prints each turn returned by Simulate. Errors from any step are printed to stderr and the program exits with code one.


## Running the tests

```
go test ./...
```

The algorithm tests work directly through the Solve function without involving the parser. Each test builds a colony in memory by creating Room structs, linking them together, and wrapping them in a Colony struct. This keeps the tests isolated and fast. The cases covered are: a colony with no path between start and end, a colony with a single linear path, a colony with two parallel paths, a single ant that should pick the shortest path and ignore the longer one, and a large ant count where all ants must be assigned with none missing.

The parser tests cover valid complete input, an invalid ant count, a missing start room, a missing end room, a duplicate room name, and a tunnel that references an undefined room.


## Packages used

Only the Go standard library. The packages imported across all files are fmt, os, bufio, strconv, strings, and sort. No external dependencies.


## Authors

Ronnie Jeff, Walter Ochieng, Alvin Agot, Juma Tonny
