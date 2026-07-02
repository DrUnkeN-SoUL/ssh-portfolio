# Go SSH TUI Portfolio

A rich, retro, interactive developer portfolio delivered securely over SSH. Built in Go using Charmbracelet's TUI ecosystem.

```bash
ssh -p 2222 localhost -o StrictHostKeyChecking=no
```

## Technologies & Frameworks

*   **Bubble Tea (`bubbletea`)**: Stateful model-view-update TUI loop.
*   **Wish (`wish`)**: Middleware-oriented SSH server setup.
*   **Lip Gloss (`lipgloss`)**: Declarative terminal layout & styling.
*   **Viewport (`bubbles/viewport`)**: Terminal viewport control for scrolling large contents.
*   **Go QR Code (`go-qrcode`)**: Half-block QR code rendering for link scanning.

## Features

*   🌌 **Retro Matrix Intro**: Smooth pseudo-random star field and retrowave vertical gradient sun with horizon scanning lines.
*   🏁 **Boot Sequence Simulation**: Displays mocked initialization tasks matching system environments.
*   🏷️ **Bilingual Tabs**: Interactive tabs (whoami, experience, featured builds, capability levels, contacts).
*   🚀 **Performance-Optimized**: Uses cell-hash sequences and pre-allocated rendering grids to minimize garbage collection pressure during tick cycles.

## Local Development & Running

### Prerequisites

*   Go 1.23+

### Running the App

```bash
# 1. Run server (starts on default port 2222)
go run main.go

# 2. Or run with a custom port
go run main.go 2223

# 3. Connect from another terminal session
ssh -p 2222 guest@localhost -o StrictHostKeyChecking=no
```

### Makefile Controls

The root directory includes a `Makefile` supporting containerized builds:

```bash
# Build the builder container
make build

# Extract the compiled binary to the folder
make extract

# Run the local binary directly
make run
```

## Docker Deployments

The multi-stage `Dockerfile` compiles the Go app in a lightweight Alpine-based container, exposing port `2222`.

```bash
docker build -t ssh-portfolio -f Dockerfile .
docker run -p 2222:2222 -v $(pwd)/data:/data ssh-portfolio
```
