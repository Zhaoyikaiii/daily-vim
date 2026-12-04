# Daily Vim

[中文使用指南](README.zh-CN.md)

Learn Vim in Zed with 100 Go editing exercises. The terminal gives you a task. Edit the file in Zed and save it. When the text matches the target, Zed opens the next unfinished lesson at its starting cursor position.

## Start training

Install Go 1.24 or later and put the Zed CLI (`zed`) on your PATH. In Zed's command palette, run `workspace: toggle vim mode` if Vim mode is off. [Zed Vim mode guide](https://zed.dev/docs/vim)

From the repository root, choose one way to start.

| Where to train | What to run |
| --- | --- |
| Inside Zed | Run `zed .` to open the entire repository. In the command palette, run `task: spawn` and choose **Daily Vim (English)** or **Daily Vim (中文)**. The tasks are defined in [.zed/tasks.json](.zed/tasks.json). |
| From a terminal | Run `go run .` for English or `go run . -lang zh` for Chinese. Both languages share your progress. Use `-zed "/path/to/zed"` to specify the CLI location if needed. |

## Try lesson 001

1. A fresh session opens `.daily/001/lesson_001.go`. In `const portt = 8080`, the cursor sits on the second `t`.
2. Press `Esc` for Normal mode, then `x` to delete that character.
3. Type `:w` and press `Enter`. The saved line now reads `const port = 8080`. The trainer marks lesson 001 complete and opens lesson 002.

**What counts as a pass?** The trainer reads the saved file for the lesson selected in the terminal. Any editing sequence can pass. Zed's other tabs, unsaved edits and actual keystrokes are outside the trainer's view. Use the terminal to switch lessons. Clicking another editor tab leaves the selected lesson active.

Checks accept LF or CRLF and one optional final newline. Other whitespace counts. After you change the starter, a mismatch shows the first differing line.

## Terminal controls

Focus the terminal for these keys. Focus the Go file for Vim commands.

| Key | Action |
| --- | --- |
| `h` / `a` / `g` | Toggle a hint, one suggested key sequence, or the target code. |
| `l` or `Tab` | Open or close the lesson list. Press `Enter` to open its selection. |
| Number, then `Enter` | Go directly to a lesson, including from the practice screen. |
| `j` / `k`, `↓` / `↑` | Scroll or move the selection. Use `PgDn` / `PgUp` to move by a page. |
| `e` | Reopen the selected exercise in Zed at its starting cursor position. |
| `r`, then `y` | Restore the starting code and clear this lesson's completion mark. |
| `q` | Quit. On restart, resume the selected lesson. |

## Lessons and progress

Every ten lessons introduces a new topic, from modes, motions and text objects through search, line editing, visual blocks, substitutions, registers and macros to Go refactoring.

The [embedded case files](internal/catalog/data/cases/) contain the starter, target, starting cursor and suggested keys. Each lesson has an [English](internal/catalog/data/en/) and a [Chinese](internal/catalog/data/zh/) description. To add a lesson, append the next consecutive ID in all three sets and run `go test ./...` from the repository root.

Each lesson keeps its own saved draft under `.daily/`. Ent and a pure-Go SQLite driver store the selected lesson number and completed lesson IDs in `.daily/progress.sqlite`. You can return to an unfinished draft from the list, or reset a completed lesson to practice it again.
