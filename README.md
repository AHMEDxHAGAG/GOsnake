# GOsnake

![GOsnake gameplay — choosing the Timed mode on the landing screen, then playing with a colour-changing snake and apple](gameplay.gif)

A Snake game for the terminal, written in [Go](https://go.dev/) with
[Bubble Tea v2](https://github.com/charmbracelet/bubbletea),
[Lip Gloss v2](https://github.com/charmbracelet/lipgloss), and
[Tone](https://github.com/charmbracelet/tone).

Steer the snake around a board sized to your terminal, eat apples to grow and
score, and do not hit the walls or your own body. Pick between an endless
**Default** mode that gets faster with every apple and a **Timed** mode that
gives you a shrinking countdown per apple. Your highest score is saved between
runs, the snake takes on the colours of the apples it eats, and the whole game
— landing screen, pause, wrong panel size warning, and game over — runs in the
terminal's alternate screen under the window title `GOsnake`.

## Contents

- [Features](#features)
- [Requirements](#requirements)
- [Quick start](#quick-start)
- [How to play](#how-to-play)
- [Controls](#controls)
- [Game modes](#game-modes)
- [Difficulty and terminal size](#difficulty-and-terminal-size)
- [Scoring and the saved highest score](#scoring-and-the-saved-highest-score)
- [The snake, apples, and colours](#the-snake-apples-and-colours)
- [Screens and state machine](#screens-and-state-machine)
- [Board coordinates and game equations](#board-coordinates-and-game-equations)
- [Project structure](#project-structure)
- [Architecture](#architecture)
- [Packages and files](#packages-and-files)
- [Tech stack](#tech-stack)
- [Development](#development)
- [Troubleshooting](#troubleshooting)

## Features

- **Two game modes** — endless *Default* and countdown *Timed*, chosen on the
  landing screen.
- **Progressive speed** in Default mode: every apple makes the tick interval
  3 ms shorter, down to a 49 ms floor.
- **Shrinking per-apple timer** in Timed mode: every apple resets the
  countdown to a new allowance, 5 seconds shorter than the last, down to a
  20-second floor.
- **Terminal-sized board** — the board fills your terminal window. Choose the
  panel size on the landing screen to choose your difficulty: smaller panel,
  harder game.
- **Locked panel size during play** — resizing the terminal mid-game shows a
  "Wrong Panel Size" screen; restore the exact size you started with to resume.
- **Colourful snake and apples** — the apple cycles through an 11-colour
  palette, and the snake's body progressively takes on the colours of the
  apples eaten. The game border is a blended multi-colour gradient.
- **Pause** with `p` / `Space` at any time (this also pauses the Timed
  countdown).
- **Persistent highest score** — stored in `~/.goSnakeMaxScore` and shown in
  the header during play.
- **Game over screen** with one-key restart (`r`) back to the landing screen.
- **Arrow keys and WASD** both work; `q` or `Ctrl+C` quits from every screen.
- **Animated big titles** rendered with the `doom` ASCII font (landing,
  "Paused", "Wrong Panel Size", "Game Over").

## Requirements

- Go **1.27.4** or newer (see `go.mod`).
- A terminal. A reasonably sized one: the board is sized to the terminal
  window (see [Difficulty and terminal size](#difficulty-and-terminal-size)),
  and the snake always starts at the fixed cell `(5, 1)`, so very small
  panels may not show or play normally.

## Quick start

Clone the repository and run it from the repository root:

```bash
git clone https://github.com/AHMEDxHAGAG/GOsnake.git
cd GOsnake
go run ./cmd/snake
```

Or build a binary first and run that:

```bash
go build -o gosnake ./cmd/snake
./gosnake
```

Running from inside `cmd/snake` with `go run .` works too — it is the same
`main` package.

## How to play

1. **Landing screen.** The `GOsnake` title is shown with two mode options,
   `Default` and `Timed`. Move the `Pick ->` marker with `w` / `↑` (Default)
   and `s` / `↓` (Timed).
2. **Set your difficulty (optional).** Resize the terminal before starting:
   the landing board tracks the window size, and the size at the moment you
   start becomes your board. *The smaller the panel, the higher the
   difficulty.*
3. **Start.** Press `Enter`. The current panel size is locked in as the
   original board size, and the game begins immediately.
4. **Play.** The snake starts near the top of the board (head at `(5, 1)`)
   moving right. Steer it onto the apple (`⬤`) to eat, grow by one cell, and
   increase your score. Hitting a wall or your own body ends the game; in
   Timed mode, letting the countdown reach zero ends it too.
5. **Pause (optional).** Press `p` or `Space` to pause; press `p` / `Space`
   again to resume.
6. **Game over.** Press `r` to reset everything and return to the landing
   screen (where you pick a mode and panel size again), or `q` / `Ctrl+C` to
   quit.

The header line during play always shows the score and the controls, for
example:

```
Score: 5 | Highest: 36 | Timer: 93s        wasd/Arrows to control, q/ctrl+c to quit, p/space to toggle pause
```

In Default mode there is no `Timer:` segment.

## Controls

### Landing screen

| Key              | Action                    |
| ---------------- | ------------------------- |
| `w` / `↑`        | Select **Default** mode   |
| `s` / `↓`        | Select **Timed** mode     |
| `Enter`          | Start the game (locks the current panel size as the board size) |
| `q` / `Ctrl+C`   | Quit                      |

### In game

| Key                  | Action                                  |
| -------------------- | --------------------------------------- |
| `w` / `↑`            | Move up                                 |
| `a` / `←`            | Move left                               |
| `s` / `↓`             | Move down                               |
| `d` / `→`            | Move right                              |
| `p` / `Space`        | Pause / resume                          |
| `q` / `Ctrl+C`       | Quit (saves the highest score)          |

The snake cannot reverse into itself: a direction press that would turn the
head straight back into the neck segment is ignored.

### Pause screen

| Key              | Action                  |
| ---------------- | ----------------------- |
| `p` / `Space`    | Resume the game         |
| `q` / `Ctrl+C`   | Quit                    |

### Wrong Panel Size screen

Shown when the terminal no longer matches the exact size locked in at
`Enter`. Restore that size to return to the game.

| Key              | Action                  |
| ---------------- | ----------------------- |
| `q` / `Ctrl+C`   | Quit                    |

### Game Over screen

| Key              | Action                                                        |
| ---------------- | ------------------------------------------------------------- |
| `r`              | Reset (snake, apple, colours, speed, timer, mode) and return to the landing screen |
| `q` / `Ctrl+C`   | Quit                                                          |

## Game modes

The mode is chosen on the landing screen and stored as
`utility.Mode` (`Default` or `Timed`).

|                    | **Default**                                             | **Timed**                                                            |
| ------------------ | ------------------------------------------------------- | -------------------------------------------------------------------- |
| Time limit         | None — endless                                          | A countdown per apple; reaching zero ends the game |
| Base tick interval | 100 ms                                                  | 100 ms                                                               |
| Effect of eating   | Snake speeds up: interval −3 ms per apple, floored at 49 ms (reached after 17 apples) | Speed never changes; the timer allowance shrinks (see below) and the countdown resets |
| Timer allowance    | —                                                       | Starts at 120 s; each apple resets the countdown to an allowance 5 s shorter, down to a 20 s floor |
| Header             | `Score: N \| Highest: M`                                | `Score: N \| Highest: M \| Timer: Ts`                                |

### Default mode

- The stopwatch interval starts at **100 ms** (`utility.NewSpeed()`).
- Every apple eaten calls `utility.SpeedUp`, subtracting **3 ms** while the
  interval is still above 50 ms. The reachable floor is **49 ms**, reached
  after 17 apples; after that, the speed stays constant.
- The game only ends by hitting a wall or your own body.

### Timed mode

- On top of the fixed 100 ms stopwatch interval, a separate countdown timer
  (`utility.Timer`) starts at **120 seconds**.
- On every stopwatch tick the countdown is reduced by the current tick
  interval (100 ms in Timed mode, since the speed never changes). If it
  reaches zero, the run ends.
- Eating an apple calls `Timer.LevelTimeUp()`: the per-apple allowance is
  reduced by **5 seconds** (while it is above 20 s) and the countdown is reset
  to the new allowance. So the windows are 120 s, 115 s, 110 s, …, 20 s, and
  then 20 s for every further apple.
- The header shows the remaining time as whole seconds plus one
  (`(remaining /time.Second) + 1`), e.g. `Timer: 93s`.
- Pausing stops the stopwatch, so the countdown pauses too.

## Difficulty and terminal size

Difficulty is the size of your terminal panel, chosen on the landing screen:

- The landing board always resizes with the terminal window.
- Pressing `Enter` records the current height and width as the *original*
  board dimensions (`Board.OrgHeight` / `Board.OrgWidth`) and starts the game
  on a board of exactly that size.
- A **smaller panel means a harder game**: less room to manoeuvre, walls
  closer together, and the snake's fixed start at `(5, 1)` relatively closer
  to the action.
- **You cannot change the panel size after the game starts.** During play
  (but not on the landing screen) every window-size check compares the
  current size with the locked original size. Any mismatch — even making the
  terminal *bigger* — switches to the **Wrong Panel Size** screen
  ("*Cant Change The Panel Size While Playing*") and the snake stops moving.
  Resize back to the **exact** original size and play resumes automatically;
  making the panel large again is not enough, it must match exactly.

## Scoring and the saved highest score

- `Apple.Count` is the current score: **+1 per apple eaten**.
- `Apple.MaxScore` is the highest score. It is loaded when an apple is
  created and raised in memory whenever the current score passes it.
- The highest score is persisted to a plain-text file in your home
  directory:

  ```
  ~/.goSnakeMaxScore
  ```

  The file contains just the number (no newline). If it does not exist, it is
  created with `0` on first use. Deleting the file resets the record to 0.
- The stored value is written when you quit mid-game with `q` / `Ctrl+C`, when
  a run ends by hitting a wall or your own body, and when a Timed countdown
  runs out.
- After a run ends, pressing `r` creates a fresh apple, which reloads the
  saved highest score, so the header on the next run shows the updated record.

## The snake, apples, and colours

### Snake

- Length **2** at the start: head at `(5, 1)`, neck at `(4, 1)`, facing
  **Right**. (Older versions started in the centre; the current start is
  fixed at those coordinates.)
- The body is a `[]board.Position`, head first. Each tick a new head cell is
  inserted; unless an apple was eaten, the tail cell is dropped, so the snake
  keeps its length. Eating keeps the tail, so the snake grows by one.
- Self-collision excludes the head itself (index 0); hitting any other
  segment ends the game.

### Apple

- There is always exactly **one** apple on the board, drawn as `⬤` in its
  current colour — the same glyph as the snake, distinguished by colour.
- A new apple spawns at a random free cell: random positions are retried
  until one is not occupied by the snake's body.
- The very first apple of a run is spawned avoiding the snake's starting
  cells `(5, 1)` and `(4, 1)`.

### Colours

- Colours come from the `charm.land/tone` palette, tracked by
  `utility.ColorTrack`. The palette, in order, is:

  ```
  Hazy, Blush, Bok, Salt, Uni, Sardine, Lichen, Mauve, Tuna, Yam, Cheeky
  ```

- The tracker starts at index 2, so the **first apple is `Bok`**, and each
  spawned apple takes the next colour, cycling through the palette.
- The snake starts coloured `Hazy` / `Blush`. Every apple eaten appends that
  apple's colour to the snake's colour list, so as the run progresses the
  snake becomes a multicoloured trail of the apples it has collected, and the
  border of the game board blends
  `Cherry → Charple → Guac → Charple → Sriracha`.
- Restarting a run (`r` on the Game Over screen) resets the colour tracker,
  so the sequence starts over.

## Screens and state machine

The UI is a small state machine. `views.Page` has five values, and
`Model.Update` dispatches every message to a per-screen handler:

| Page (`views.Page`) | Screen                                        | Entered from | Exits to |
| ------------------- | --------------------------------------------- | ------------ | -------- |
| `Landing`           | `GOsnake` title, mode pick (`Default` / `Timed`), difficulty/panel-size instructions | Program start; `r` on the Game Over screen | `Game` on `Enter`; quit on `q` / `Ctrl+C` |
| `Game`              | The board, score header                       | `Enter` on Landing; resume from Pause; size restored on Unplayable | `Pause` on `p` / `Space`; `Unplayable` on any panel-size mismatch; `End` on wall/self collision or Timed timeout; quit on `q` / `Ctrl+C` |
| `Pause`             | "Paused" message over the score header        | `p` / `Space` in game (stops the stopwatch) | `Game` on `p` / `Space` (restarts the stopwatch); quit on `q` / `Ctrl+C` |
| `Unplayable`        | "Wrong Panel Size" message                    | Any size mismatch detected during play | `Game` automatically when the exact original size is restored; quit on `q` / `Ctrl+C` |
| `End`               | "Game Over" message                           | Wall/self collision, or Timed countdown reaching zero (highest score saved at this point) | `Landing` on `r` (full reset); quit on `q` / `Ctrl+C` |

Every screen is rendered in the alternate screen with the window title
`GOsnake`.

## Board coordinates and game equations

This section is the exact geometry the code uses — useful if you want to
reason about (or change) the game.

### Coordinates

- `Board.Width` / `Board.Height` are the terminal width/height in cells,
  set from every `tea.WindowSizeMsg`. Before the first resize message the
  board defaults to **10 × 10**.
- A logical cell is rendered **2 terminal columns wide** (the snake/apple
  glyph `⬤` followed by a space; an empty cell is two spaces). That is why
  the playable width is half the terminal width:

  ```
  playable X:  1 <= X < Width/2          (integer division)
  playable Y:  1 <= Y < Height-2
  ```

  The render loop in `snakeBoardComponent` draws exactly those ranges
  (`x` from 1 to `< Width/2`, `y` from 1 to `< Height-2`), inside a bordered
  Lip Gloss panel of height `Height-1` (border included).

### Collisions

`board.CheckBoundries` ends the run when the head position — checked at the
start of a tick, before moving — satisfies:

```
X == 0  or  X == Width/2        (left / right wall)
Y == 0  or  Y == Height-2       (top / bottom wall)
```

Self-collision (`Snake.CheckHitBody`) ends the run when the head equals any
body segment other than index 0 (the head itself). Both go to the Game Over
screen, and the highest score is saved.

### Apple spawning

`Board.GetRandomPos` picks the next apple uniformly-ish over the interior
with a parity-dependent range (so the rightmost playable column is excluded
on even widths):

```
even Width:  X = rand.Intn(Width/2 - 2) + 1      → 1 .. Width/2-2
odd Width:   X = rand.Intn(Width/2 - 1) + 1      → 1 .. Width/2-1
always:      Y = rand.Intn(Height - 3) + 1       → 1 .. Height-3
```

Positions that land on the snake's body are rejected and re-rolled
(`Apple.NextApple` loops until it finds a free cell).

### Speed (Default mode)

```
interval(n) = 100 - 3n  ms    while the previous interval is > 50 ms
minimum     = 49 ms, reached after 17 apples
```

Each `SpeedUp` subtracts 3 ms only if the current interval is above 50 ms,
so from 52 ms it steps to 49 ms and then never changes again. The stopwatch
interval (`Stopwatch.Interval`) is updated to the new speed after every tick,
so it takes effect on the following tick.

### Timer (Timed mode)

After the *n*-th apple eaten, the per-apple allowance is:

```
allowance(n) = max(20, 120 - 5n) seconds     (n = 0 → 120 s, n = 20 → 20 s)
```

The countdown starts at the allowance and is decreased by the current tick
interval on every tick. `LevelTimeUp` (called when an apple is eaten in
Timed mode) subtracts 5 s from the allowance while it is above 20 s and
resets the countdown to the new allowance; the countdown reaching `<= 0` ends
the run. The header displays `(remaining / time.Second) + 1` seconds.

### Movement and reversing

On each tick the head moves one cell in the current `Direction`
(`Up`: `Y--`, `Down`: `Y++`, `Left`: `X--`, `Right`: `X++`). `ChangePos`
ignores a new direction that points straight back into the neck segment:
it derives the head-to-neck direction from `Body[0] - Body[1]` and refuses
the exact opposite, preventing an instant self-collision by reversing.

## Project structure

```
.
├── gameplay.gif            # Recorded gameplay shown at the top of this README
├── README.md
├── go.mod
├── go.sum
├── cmd/
│   └── snake/
│       └── main.go         # Entry point: calls tui.StartTui()
└── internal/
    ├── tui/                # Bubble Tea program: model, per-screen updates, dispatch
    │   ├── tea.go          # Model struct, DefaultModel(), StartTui()
    │   ├── init.go         # Init() — starts the stopwatch
    │   ├── update.go       # Update() — dispatch by Page
    │   ├── view.go         # View() — dispatch by Page, alt screen + title
    │   ├── landingUpdate.go
    │   ├── snakeUpdate.go  # Gameplay keys + tick logic (move, collisions, timer)
    │   ├── pauseUpdate.go
    │   ├── unPlayableUpdate.go
    │   ├── endGameUpdate.go
    │   └── views/          # Rendering: landing, game board, messages, header
    │       ├── sharedComponents.go  # Page enum, shapes, score/header line
    │       ├── landingView.go
    │       ├── gameView.go
    │       └── messageView.go
    └── game/               # Pure game logic (no rendering)
        ├── board/
        │   └── board.go    # Board size, Position, random pos, boundary/size checks
        ├── snake/
        │   └── snake.go    # Snake body, direction, movement, eating, collisions
        ├── apple/
        │   └── apple.go    # Apple position, score/max score, colour, spawning
        └── utility/
            ├── mode.go     # Mode enum: Default, Timed
            ├── speed.go    # Speed (time.Duration); 100 ms start, SpeedUp floor logic
            ├── timer.go    # Timed-mode countdown and per-apple allowance
            ├── color.go    # Colour palette and ColorTrack sequence
            └── file.go     # ~/.goSnakeMaxScore read/write
```

## Architecture

### Startup

`cmd/snake/main.go` is seven lines: it calls `tui.StartTui()`, which builds
the default model and runs a Bubble Tea program. If `program.Run()` returns
an error it prints `Problem Happened: <error>` and exits with status 1.

`DefaultModel()` wires up the whole game:

- a fresh `board.Board` (10 × 10 until the first window-size message),
- a fresh `snake.Snake` (length 2 at `(5, 1)` / `(4, 1)`, facing Right,
  colours `Hazy` / `Blush`),
- a `utility.ColorTrack` (palette index starting at 2),
- an `apple.Apple` (highest score loaded from `~/.goSnakeMaxScore`, first
  apple spawned off the snake's start cells, colour `Bok`),
- `utility.Speed` of 100 ms and a Bubbles stopwatch created with that interval,
- a `utility.Timer` (120 s allowance/countdown),
- mode `utility.Default`, page `views.Landing`.

`Init()` simply returns the stopwatch's init command, which starts the tick
messages flowing.

### The model

`Model` (in `internal/tui/tea.go`) is the single Bubble Tea model holding
pointers to the game state plus UI state:

```go
type Model struct {
    Snake        *snake.Snake
    Apple        *apple.Apple
    Board        *board.Board
    Mode         utility.Mode
    Stopwatch    stopwatch.Model
    Page         views.Page
    Speed        utility.Speed
    Timer        *utility.Timer
    ColorTracker *utility.ColorTrack
}
```

### Update dispatch

`Update` switches on `m.Page` and delegates to one handler per screen:

- `Landing` → `landingUpdate` — mode selection, resize tracking, `Enter` to start.
- `Game` → `snakeUpdate` — steering keys, pause toggle, quit (with save),
  and the tick logic below. It also flips to `Unplayable` if the panel size
  no longer matches the locked original size.
- `Pause` → `pauseUpdate` — `p` / `Space` toggles the stopwatch and resumes.
- `Unplayable` → `unPlayableUpdate` — returns to `Game` as soon as the exact
  original size is restored.
- `End` → `endGameUpdate` — `r` rebuilds snake/apple/colour tracker/speed/
  timer, resets the mode to `Default`, and goes back to `Landing`.

Every handler forwards the message to the stopwatch so `Toggle`/`Init` stay
consistent, and `snakeUpdate` additionally writes the current `Speed` back
into `Stopwatch.Interval` after each message.

### One game tick

On each `stopwatch.TickMsg` in the game handler (`snakeUpdate`):

1. **Timed countdown:** if the timer is above zero, reduce it by the current
   speed interval. In Timed mode, if it has reached zero, save the highest
   score and go to the Game Over screen.
2. **Collision check:** take the head position and test it against the walls
   (`board.CheckBoundries`) and the snake's own body (`CheckHitBody`). On a
   hit, save the highest score and go to the Game Over screen.
3. **Move:** `Snake.UpdateBody` advances the head one cell in the current
   direction and inserts it at the front of the body.
   - If the new head is on the apple: append the apple's colour to the
     snake's colours, `Count++`, raise `MaxScore` if beaten, spawn the next
     apple (new colour, free cell), and then either speed up (Default:
     −3 ms) or shrink/reset the timer allowance (Timed: −5 s, floor 20 s).
   - Otherwise, drop the tail cell so the length stays the same.

### Views

`View()` switches on the page and renders with `tea.NewView` in the alternate
screen with the window title `GOsnake`:

- **Landing** (`LandingView`): a `Charple`-bordered panel containing the
  `GOsnake` title in the `doom` ASCII font (`go-figure`), the difficulty and
  locked-panel-size instructions, and the `Default` / `Timed` list with a
  `Pick ->` marker on the selected mode (Lip Gloss `list`).
- **Game** (`GameView`): the shared header line plus the board. The board is
  built cell by cell — snake body cells are `⬤ ` in the segment's colour,
  the apple is `⬤ ` in the apple's colour, empty cells are two spaces —
  inside a panel whose border blends five tone colours.
- **Pause / Unplayable / End** (`MessageView`): the shared header plus a
  bordered panel with a big `go-figure` title and a one-line instruction —
  "Paused" (resume with `p`/`Space`, Charple border), "Wrong Panel Size"
  (Pom border), "Game Over" (Pom border, `q` to quit / `r` to restart).

The shared header (`titleComponent`) shows
`Score: <n> | Highest: <m>` on the left (plus `| Timer: <t>s` in Timed mode)
and the control hints on the right:
`wasd/Arrows to control, q/ctrl+c to quit, p/space to toggle pause`.

## Packages and files

| Package | Files | Responsibility |
| ------- | ----- | -------------- |
| `cmd/snake` (`main`) | `main.go` | Entry point; calls `tui.StartTui()`. |
| `internal/tui` | `tea.go` | `Model` struct, `newModel`, `DefaultModel` wiring, `StartTui` (program run + error exit). |
| `internal/tui` | `init.go` | `Model.Init` — starts the stopwatch. |
| `internal/tui` | `update.go` | `Update` dispatch by `Page` to the per-screen handlers. |
| `internal/tui` | `view.go` | `View` dispatch by `Page`; alternate screen, `GOsnake` window title. |
| `internal/tui` | `landingUpdate.go` | Mode pick (`w`/`s`/arrows), resize tracking, `Enter` locks the original panel size and starts. |
| `internal/tui` | `snakeUpdate.go` | Gameplay: steering, pause toggle, quit-with-save, panel-size guard, and the per-tick logic (timer, collisions, move/eat). |
| `internal/tui` | `pauseUpdate.go` | Resume on `p`/`Space` (toggles stopwatch), quit. |
| `internal/tui` | `unPlayableUpdate.go` | Returns to the game when the locked size is restored exactly; quit. |
| `internal/tui` | `endGameUpdate.go` | `r` full reset back to Landing; quit. |
| `internal/tui/views` | `sharedComponents.go` | `Page` enum (`Landing`, `Game`, `Pause`, `Unplayable`, `End`), cell shapes (`⬤ `, two spaces), and the score/header line. |
| `internal/tui/views` | `landingView.go` | Landing screen: `doom`-font title, instructions, mode list with `Pick ->` marker. |
| `internal/tui/views` | `gameView.go` | Game board rendering: gradient border, coloured snake/apple cells. |
| `internal/tui/views` | `messageView.go` | Shared centred message screen for Pause, Wrong Panel Size, and Game Over. |
| `internal/game/board` | `board.go` | `Position{X, Y}`; `Board{Width, Height, OrgWidth, OrgHeight}`; `New` (10×10), `GetRandomPos`, `SetBoardDimensions`, `SetOrgBoardDimensions`, `CheckBoundries`, `CalcRightBoundry`, `CheckPanelSize` (exact-size equality). |
| `internal/game/snake` | `snake.go` | `Direction` (`Up`/`Left`/`Down`/`Right`), `Body`, `Snake{Direction, Body, BodyColor}`; `New`, `ChangePos` (no-reverse rule), `UpdateBody` (move/eat/grow/score/speed-or-timer), `CheckPosBody`, `CheckHitBody`. |
| `internal/game/apple` | `apple.go` | `Apple{Count, MaxScore, Pos, Color}`; `New` (loads highest score, spawns first apple), `NextApple` (next palette colour + retry-until-free spawn). |
| `internal/game/utility` | `mode.go` | `Mode` enum: `Default`, `Timed`. |
| `internal/game/utility` | `speed.go` | `Speed` (= `time.Duration`); `NewSpeed` (100 ms), `SpeedUp` (−3 ms while > 50 ms). |
| `internal/game/utility` | `timer.go` | `Timer` countdown/allowance; `NewTimer` (120 s), `LevelTimeUp` (−5 s while > 20 s, then reset countdown), `ReduceCurrTime`, `GetCurTimer`, `GetOrgTimer`. |
| `internal/game/utility` | `color.go` | `Colors` palette (11 `tone.Key`s) and `ColorTrack.GetNextColor` cycling sequence starting at index 2. |
| `internal/game/utility` | `file.go` | Highest-score persistence in `~/.goSnakeMaxScore`: `GetMaxScore` (creates a `0` file if missing), `UpdateMaxScore` (writes the plain integer). |

## Tech stack

| Dependency | Version (from `go.mod`) | Used for |
| ---------- | ----------------------- | -------- |
| [Go](https://go.dev/) | 1.27.4 | Language / toolchain |
| `charm.land/bubbletea/v2` | v2.4.1 | Terminal UI framework: program, model/update/view loop, window-size and key messages, alternate screen |
| `charm.land/bubbles/v2/stopwatch` | v2.2.2 (Bubbles) | The game tick timer; its interval doubles as the game speed and it can be toggled for pause |
| `charm.land/lipgloss/v2` | v2.1.1 | Styling and layout: borders (including border colour blending), centred panels, the mode list, per-cell colours |
| `charm.land/tone` | v0.2.0 | Named colour palette (`tone.Key`) for the snake, apple, borders, and text |
| `github.com/common-nighthawk/go-figure` | v0.0.0-20210622060536 | Big ASCII titles (`doom` font) for the landing, pause, wrong-size, and game-over screens |

## Development

```bash
go vet ./...                                   # static checks
go build -o gosnake ./cmd/snake                # build the binary
gofmt -l .                                     # list unformatted files
go test ./...                                  # (see note below)
```

There are currently **no automated tests** in this repository — `go test ./...`
reports `[no test files]` for every package. The build above (`go vet` +
`go build`) is the available sanity check.

## Troubleshooting

- **"Wrong Panel Size" screen appears.** You resized the terminal after
  pressing `Enter`. Resize it back to exactly the size it was when the game
  started — the same width *and* height — and the game resumes on its own.
  (Resizing is free on the landing screen; the size only locks once a run
  starts.)
- **The snake or apple is not visible / the panel looks broken.** The panel
  is probably too small: each logical cell is 2 columns wide and the snake
  starts at the fixed cell `(5, 1)`. Restart to the landing screen (`r` on
  the Game Over screen, or quit and relaunch) in a larger terminal.
- **My highest score disappeared.** The record lives in the plain-text file
  `~/.goSnakeMaxScore` in your home directory. If that file was deleted or
  your home directory changed, it is recreated at `0`. To reset the record
  deliberately, delete that file.
- **`go run` fails with a module error.** Run the commands from the
  repository root (the directory containing `go.mod`), or from `cmd/snake`
  with `go run .`.
