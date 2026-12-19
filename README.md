# GOsnake

A Snake game for the terminal, written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) (v2).

The snake moves on a board sized to your terminal window. Steer it to eat apples (`0`), grow longer, and avoid the walls and your own body.

## Requirements

- Go 1.27.4 or newer (see `go.mod`)
- A terminal

## Run

From the repository root:

```bash
go run ./cmd/snake
```

Or build a binary first:

```bash
go build -o gosnake ./cmd/snake
./gosnake
```

## Controls

| Key        | Action         |
| ---------- | -------------- |
| `w`        | Move up        |
| `a`        | Move left      |
| `s`        | Move down      |
| `d`        | Move right     |
| `q` / `Ctrl+C` | Quit the game |

## How to play

- The snake (`■`) starts in the center of the board, moving right.
- Eat an apple (`0`) to grow by one cell and increase the score.
- The board (`=`) is bounded by walls. Hitting a wall or your own body ends the game and exits the program.
- The game runs in the alternate screen with the window title `GOsnake`, and resizes with your terminal window.
- The score is shown in the top-right corner.

## Project structure

```
.
├── cmd/snake/          # Entry point: Bubble Tea model (Update/View) and main()
├── internal/
│   ├── board/          # Board size, positions, random positions, wall checks
│   ├── snake/          # Snake body, direction, movement, self-collision
│   └── apple/          # Apple position, score counter, spawning
├── go.mod
└── go.sum
```

| Package               | Responsibility                                                                 |
| --------------------- | ------------------------------------------------------------------------------ |
| `cmd/snake` (`main`)  | Bubble Tea `model` that embeds `Snake`, `Apple`, and `Board`; renders the view; ticks every 100 ms via Bubbles' stopwatch |
| `internal/board`      | `Board{Width, Height}`, `Position{X, Y}`, center/random positions, boundary detection |
| `internal/snake`      | `Snake` with a `Body` of positions and a `Direction` (`Up`, `Left`, `Down`, `Right`) |
| `internal/apple`      | `Apple` with the current position and `Count` (the score); spawns on a free cell |

## Tech stack

- [Go](https://go.dev/) 1.27.4
- [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) (`charm.land/bubbletea/v2`) — terminal UI framework
- [Bubbles v2](https://github.com/charmbracelet/bubbles) (`charm.land/bubbles/v2/stopwatch`) — game tick timer (100 ms interval)

Game loop: on each stopwatch tick, the game checks whether the head hit a wall or the snake's own body, then moves the snake one cell — growing and spawning a new apple if it ate one.

## Development

```bash
go vet ./...
go build -o gosnake ./cmd/snake
```

There are currently no automated tests in this repository.

## Clone

```bash
git clone https://github.com/AHMEDxHAGAG/GOsnake.git
cd GOsnake
go run ./cmd/snake
```
