# ▲ Athena Live — Sports & Esports TUI Live Monitor

**Athena** is a fast, keyboard-driven Terminal User Interface (TUI) application written in **Go** using the [Charm](https://charm.sh) ecosystem (`Bubble Tea`, `Lip Gloss`, `Bubbles`). It tracks live match scores, map progression, and round-by-round updates directly in your terminal.

---

## ✨ Features

* **Live Match Tracking:** Real-time series scores, map pool progression, and current map round scores.
* **Smart Team Search & Alias Resolution:** Supports fuzzy matching, multiple separators (`vs`, `-`, `/`, `против`), clan-tag stripping, and multilingual team aliases (English & Russian).
* **Customizable Themes:** Switch between **Dark Gothic**, **Nordic Frost**, and **Cyberpunk Neon** color palettes on the fly.
* **Multiple Disciplines Layout:** Built-in navigation structure for Esports (`CS2`, `Dota 2`, `Valorant`, `LoL`) and traditional sports. *(currently only CS2 is supported)*
* **Dual Viewing Modes:**
  * *Listen Mode:* Compact live scoreboard and map breakdown.
  * *Live-Text Mode:* Streaming commentary log layout. *(in development)*

---

## 🚀 Quick Start

### Option 1: Run the Pre-built Binary (Windows)
1. Go to the **[Releases](../../releases)** page.
2. Download the latest `athena.exe`.
3. Run it directly in Windows Terminal, PowerShell, or CMD.

### Option 2: Build from Source
1. Clone the repository:
   ```bash
   git clone https://github.com/sayat-sagyn/athena-live
   cd athena-live
   ```
2. Copy the example endpoints configuration and set your own data sources:
   ```bash
   cp endpoints.example.go endpoints.go
   ```
3. Remove the `//go:build ignore` tag from the top of `endpoints.go` and fill in your API endpoints.
4. Install dependencies and build:
   ```bash
   go mod tidy
   go build -trimpath -ldflags="-s -w" -o athena.exe .
   ```

---

## 🎮 Controls

| Key | Action |
| :--- | :--- |
| `↑` / `↓` or `k` / `j` | Navigate menus |
| `Enter` | Confirm selection / Submit query |
| `q` / `Esc` / `Ctrl+C` | Exit application |

---

## 🛠️ Tech Stack

* **Language:** Go
* **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
* **Styling:** [Lip Gloss](https://github.com/charmbracelet/lipgloss)
* **Components:** [Bubbles](https://github.com/charmbracelet/bubbles/textinput)

---

## 📄 Disclaimer

This is a strictly non-commercial project built solely for educational and personal portfolio purposes, with no financial gain or monetization intended.
