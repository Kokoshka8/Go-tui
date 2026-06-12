# go-tui

A terminal system dashboard built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), styled after the night-sky palette of [etherlight](https://github.com/Kokoshka8/etherlight).

![go-tui preview](assets/preview.png)

## Features

- Live CPU (total + per-core), RAM, disk usage, network up/down rates, and top processes
- Gauge bars that sweep etherlight's cyan → lavender → blush gradient
- Responsive layout, panel focus cycling, per-widget refresh intervals

## Install

```sh
go install github.com/Kokoshka8/Go-tui/cmd/go-tui@latest
```

Or from a clone:

```sh
go run ./cmd/go-tui
```

## Keybinds

| key | action |
|-----|--------|
| `q` / `ctrl+c` | quit |
| `tab` | cycle panel focus |

## Configuration

Optional TOML config at `~/.config/go-tui/config.toml` (sane defaults if missing):

```toml
[widgets.cpu]
enabled = true
interval = "1s"

[widgets.procs]
enabled = true
interval = "3s"
```

Widgets: `cpu`, `mem`, `disk`, `net`, `procs`. Logs go to `~/.cache/go-tui/log`.
