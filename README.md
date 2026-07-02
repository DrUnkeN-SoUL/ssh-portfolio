# ssh-portfolio

A retro-themed, interactive developer portfolio delivered over SSH. Built with Go and [Charmbracelet](https://charm.sh/)s TUI ecosystem.

Connect with:

```bash
ssh -p 2222 localhost -o StrictHostKeyChecking=no
```

---

## Features

- **Synthwave Intro** -- animated star field, retrowave sun, and perspective grid
- **Boot Sequence** -- simulated system initialization with progress bar
- **Logo Typewriter** -- rainbow-gradient ASCII art reveal
- **Interactive TUI** -- tabbed navigation (whoami, experience, projects, skills, contact)
- **QR Code** -- half-block rendered QR linking to GitHub profile
- **Status Bar** -- live clock, uptime, scroll percentage
- **Performance Optimized** -- cell-hash star placement, pre-allocated draw grids to minimize GC pressure

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.23 |
| TUI Framework | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| SSH Server | [Wish](https://github.com/charmbracelet/wish) |
| Styling | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| QR Code | [go-qrcode](https://github.com/skip2/go-qrcode) |
| Container | Docker (multi-stage, `scratch` final) |

## Quick Start

### Prerequisites

- Go 1.23+
- Docker (for containerized builds)

### Run Locally

```bash
cd ssh-shell
go run main.go          # starts on port 2222
go run main.go 2223     # custom port
```

Then from another terminal:

```bash
ssh -p 2222 guest@localhost -o StrictHostKeyChecking=no
```

### Run with Make

```bash
make build    # build Docker image
make extract  # extract binary from container
make run      # run the binary directly
make all      # build + extract + run
make clean    # remove temp containers
```

### Run with Docker

```bash
docker build -t ssh-portfolio -f ssh-shell/Dockerfile ssh-shell/
docker run -p 2222:2222 ssh-portfolio
```

## Project Structure

```
shell-portfolio/
├── .github/workflows/   # CI/CD release workflow
├── .ssh/                # SSH host keys (git-ignored)
├── ssh-shell/
│   ├── main.go          # application source
│   ├── Dockerfile       # multi-stage build
│   ├── go.mod / go.sum  # Go module definition
│   └── .gitignore       # inner ignores
├── Makefile             # build automation
└── README.md
```

## Navigation

| Key | Action |
|-----|--------|
| `1`-`5` | Switch tabs |
| `Tab` / `Shift+Tab` | Cycle tabs |
| `↑` `↓` / `j` `k` | Scroll |
| `q` / `Ctrl+C` | Quit |

## License

MIT
