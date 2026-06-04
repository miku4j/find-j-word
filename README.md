# find-j-word

Keyboard-driven TUI job scraper for Glints (Indonesia). Browse jobs, view
descriptions, open in browser — all from the terminal.

## Prerequisites

- A **Glints account** with an active session cookie
- **Go 1.26+** (for native build), **Docker** (for container build), or **Nix**
  (for dev shell)

## Setup

1.  Open Chrome, go to glints.com and log in.
2.  Open DevTools (`F12`) → Application → Cookies →
    `https://glints.com`.
3.  Copy the `session` cookie value.
4.  Create `~/.config/find-j-word/config.json`:

    ```json
    {
        "session_cookie": "<paste session cookie here>",
        "device_id": "",
        "glints_tracking_id": "",
        "country_code": "ID",
        "location_ids": []
    }
    ```

    `device_id` and `glints_tracking_id` are optional but help with
    authentication.

## Quick Start

### Native (Go)

```bash
go build -o find-j-word .
./find-j-word
```

### Docker

```bash
docker compose up --build
```

Or run a single search:

```bash
docker compose run --rm find-j-word search -k golang -o table
```

### Nix

```bash
nix develop
go build -o find-j-word .
./find-j-word
```

## Usage

```
find-j-word               # TUI mode (default)
find-j-word search -k <keyword>      # CLI mode
find-j-word search -k golang -o json  # JSON output
find-j-word search -k java -p 2 -o table  # page 2, table output
```

### TUI Keybindings

| Key | Action |
|-----|--------|
| `j`/`k` / `↓`/`↑` | Navigate job list |
| `h`/`l` / `pgup`/`pgdn` | Scroll detail pane |
| `enter` / `o` | Open job URL in browser |
| `s` | Search jobs |
| `n` / `p` | Next / previous page |
| `esc` | Back |
| `?` | Toggle help |
| `q` / `ctrl+c` | Quit |

## Project Structure

```
.
├── main.go                  # Entry point: TUI or CLI
├── config/config.go         # Config loader (~/.config/find-j-word/config.json)
├── internal/
│   ├── scraper/             # Scraper interface + Glints implementation
│   └── tui/                 # Bubble Tea TUI (model, keys, styles)
└── pkg/models/job.go        # Job model
```
