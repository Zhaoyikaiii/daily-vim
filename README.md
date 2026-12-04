# Daily Vim

[中文使用指南](README.zh-CN.md)

Learn Vim in Zed with 100 Go editing exercises. The terminal gives you a task. Edit the file in Zed and save it. When the text matches the target, Zed opens the next unfinished lesson at its starting cursor position.

## Start training

Install Go 1.25 or later and Zed. In Zed's command palette, run `workspace: toggle vim mode` if Vim mode is off. [Zed Vim mode guide](https://zed.dev/docs/vim)

Open a terminal at the repository root and run `make` (or `go run .`). A new workspace starts in English. Press uppercase `L` (Shift+L) in the TUI to switch between English and Chinese. The trainer remembers your choice in `.daily/progress.sqlite` and uses it the next time you start. You can also set the saved language at startup with `make run ARGS="-lang zh"` or `go run . -lang en`.

The trainer looks for `zed` on `PATH` first. On macOS, it also checks the bundled CLI in `/Applications/Zed.app` and `~/Applications/Zed.app`, so installing the CLI on `PATH` is optional. For a custom install, run `go run . -zed "/path/to/Zed.app/Contents/MacOS/cli"`, using your actual path. [Zed macOS CLI guide](https://zed.dev/docs/macos#installing-the-cli)

On Windows, it also checks for `bin\Zed.exe` under standard per-user and system-wide Zed installations. For a custom install, run `go run . -zed "C:\path with spaces\Zed\bin\Zed.exe"` in PowerShell, using your actual path. If an older trainer is running, press `q` in its terminal and restart it with `make`.

Each lesson shows the edit to make and a complete suggested key sequence. In a wide terminal, the goal and keys appear on the left. The Vim technique and a hint for the starting cursor appear on the right. Narrow panes stack the same content and support scrolling with `j/k`. Edit the Go file in Zed and save it to advance.

## Try lesson 001

1. A fresh session opens `.daily/001/lesson_001.go`. In `const portt = 8080`, the cursor sits on the second `t`.
2. Press `Esc` for Normal mode, then `x` to delete that character.
3. Type `:w` and press `Enter`. The saved line now reads `const port = 8080`. The trainer marks lesson 001 complete and opens lesson 002.

**What counts as a pass?** The trainer reads the saved file for the lesson selected in the terminal. Any editing sequence can pass. Zed's other tabs, unsaved edits and actual keystrokes are outside the trainer's view. Use the terminal to switch lessons. Clicking another editor tab leaves the selected lesson active.

Checks accept LF or CRLF and one optional final newline. Other whitespace counts. After you change the starter, a mismatch shows the first differing line.

## Terminal controls

Lessons use Zed's default Vim bindings. At startup the trainer reads the current user's `keymap.json` (Windows: `%APPDATA%\Zed\keymap.json`, macOS/Linux: usually `~/.config/zed/keymap.json`). For recognized Normal-mode conflicts, the lesson explains the configured action and shows an alternative sequence. Restart the trainer after editing your bindings. [Zed key bindings](https://zed.dev/docs/key-bindings)

The footer prefers your shortcut for focusing the terminal. For example, `Esc → g → t` means press Esc in the editor, then g, then t. With default bindings and the terminal immediately below the editor, press `Esc`, press `Ctrl+W`, release both keys, then press `↓`. Once the terminal has focus, the trainer accepts the shortcuts below.

| Key | Action |
| --- | --- |
| `h` | Jump to the lesson hint in a short pane. |
| `a` | Open Codex guidance and ask about the current lesson. |
| `n` / `N` | Open the next / previous lesson in Zed from either screen. Navigation wraps at both ends and includes completed and unfinished lessons. Your saved drafts and completion marks are preserved. |
| `l` or `Tab` | Open or close the lesson list. Press `Enter` to open its selection. |
| `L` (Shift+L) | Switch the course and interface language in place and save the preference. |
| Number, then `Enter` | Go directly to a lesson, including from the practice screen. |
| `j` / `k`, `↓` / `↑` | Scroll or move the selection. Use `PgDn` / `PgUp` to move by a page. |
| `e` | Reopen the selected exercise in Zed at its starting cursor position. |
| `r` | Immediately restore the current lesson's starting code and clear its completion mark. |
| `q` | Quit. On restart, resume the selected lesson. |

## Codex guidance through MCP

Run these commands from the repository root to build the executable and install project-scoped MCP configuration:

```sh
make mcp
codex mcp list
```

Configuration is written to this project's `.codex/config.toml`, preserving other project settings and MCP servers. This file contains local absolute paths and is ignored by Git. Rerun `make mcp` after updating the source or moving the project. On Windows, use an installed Make; the command selects the `.exe` executable automatically. For a different practice directory, use `make mcp MCP_DIR="/absolute/path/to/practice"` and pass the same directory to the trainer's `-dir` argument.

Start the trainer with `make` or `go run .`. Restart an older trainer to enable its MCP connection. Reconnect MCP or open a new Codex chat after registration. In the trainer, press `a`, type a question and press `Enter`. Then tell Codex: **Read my current Daily Vim question and send guidance back to the trainer.** The trainer shows a notice when a reply arrives. Press `a` to read it, `Ctrl+P` / `Ctrl+N` to browse questions, `PgUp` / `PgDn` to scroll, and `Esc` to return to practice. Questions and guidance remain available until the trainer exits.

| MCP tool | Behavior |
| --- | --- |
| `daily_vim_get_context` | Read the latest unanswered question, or the active exercise. Includes saved code, its revision, the initial cursor, applicable key bindings and recent conversation. Use `lesson_id` for a fresh saved draft or `request_id` for the original question snapshot. |
| `daily_vim_check_answer` | Compare a saved draft with the goal without changing progress. Returns the first differing line. |
| `daily_vim_get_hint` | Request technique (1), cursor/action guidance (2), or the complete suggested keys (3). Records the requested level in this session. |
| `daily_vim_get_progress` | Read completion counts and progress by topic. |
| `daily_vim_reply` | Send guidance to a question using its `session_id`, `request_id` and `revision`. Repeated identical replies return the same receipt. |
| `daily_vim_submit_attempt` | Check the specified revision, mark a correct answer complete and open the next unfinished lesson. Requires `session_id`, `lesson_id` and `revision`. |

The TUI continues checking saves automatically. Pin checks to the `lesson_id` and `revision` returned by context when inspecting a particular answer. Delayed replies stay attached to their original question; the guidance panel labels answers that refer to an earlier saved file or another lesson.

MCP reads saved files and the lesson's initial cursor. Unsaved editor buffers, the live cursor, Vim mode and actual keystrokes are unavailable. The trainer shares its session through an authenticated loopback connection; its temporary credentials are stored in `.daily/.mcp-session.json` and removed on exit. The MCP process uses stdin/stdout and does not open another training session. [Codex MCP documentation](https://developers.openai.com/codex/mcp/)

## Lessons and progress

Every ten lessons introduces a new topic, from modes, motions and text objects through search, line editing, visual blocks, substitutions, registers and macros to Go refactoring.

The [embedded case files](internal/catalog/data/cases/) contain the starter, target, starting cursor and suggested keys. Each lesson has an [English](internal/catalog/data/en/) and a [Chinese](internal/catalog/data/zh/) description. To add a lesson, append the next consecutive ID in all three sets and run `go test ./...` from the repository root.

When `nvim` is available, the tests replay the standard keys and each recorded alternative on a temporary copy of the lesson and compare the resulting buffer with its goal.

Each lesson keeps its own saved draft under `.daily/`. Ent and a pure-Go SQLite driver store the selected lesson number and completed lesson IDs in `.daily/progress.sqlite`. You can return to an unfinished draft from the list, or reset a completed lesson to practice it again.
