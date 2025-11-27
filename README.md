# 👻 dock-ghost

> *Where did my container go?*

**dock-ghost** is a CLI-based crash investigation and timeline analysis tool for Docker containers. It reconstructs *what happened, when, and why*, making debugging actionable.

## 🚀 Features

*   **Crash History**: View a persistent log of container exits, even after they are removed.
*   **Post-Mortem Inspect**: Get a detailed report of a crash, including exit codes, errors, and config snapshots.
*   **Config Diffing**: Compare two container runs to detect configuration drift (e.g., env vars, memory limits).
*   **Timeline View**: Visualize the lifecycle (start/stop/crash) of a specific container.

## 📦 Installation

### From Releases
Download the latest binary for your OS from the [Releases](https://github.com/avirajkhare00/dock-ghost/releases) page.

### From Source
```bash
go install github.com/avirajkhare00/dock-ghost@latest
```

## 🛠 Usage

### 1. Start the Daemon
The daemon runs in the background to listen for Docker events and record them to the local database (`dock-ghost.db`).

```bash
dock-ghost daemon
# Or run in background
dock-ghost daemon &
```

### 2. View Crash History
See a list of recorded container runs and their exit statuses.

```bash
dock-ghost history
```

### 3. Inspect a Run
Get details about a specific run using its ID (from the history command).

```bash
dock-ghost inspect <run-id>
```

### 4. Diff Two Runs
Compare the configuration of two different runs to see what changed.

```bash
dock-ghost diff <run-id-1> <run-id-2>
```

### 5. View Timeline
See the chronological events for a specific container by name.

```bash
dock-ghost timeline /my-container-name
```

## 🏗 Development

### Prerequisites
*   Go 1.23+
*   Docker

### Build
```bash
go build -o dock-ghost .
```

### Run Tests
```bash
go test ./...
```

## 📄 License
MIT
