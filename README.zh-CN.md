# Daily Vim 中文使用指南

[English guide](README.md)

在 Zed 的 Vim 模式里练习 120 个 Go 编辑任务。终端显示题目，你在 Zed 里修改代码。保存的文本符合目标时，训练器记录进度，Zed 自动打开下一道未完成的题并将光标放到起点。

## 开始练习

安装 Go 1.25 或更高版本和 Zed。如果尚未开启 Vim 模式，在 Zed 命令面板运行 `workspace: toggle vim mode`。[Zed Vim 模式文档](https://zed.dev/docs/vim)

在仓库根目录的终端运行 `make` 或 `go run .`。新练习目录默认使用英文。在 TUI 按大写 `L`（Shift+L）即可切换中英文。选择会存入 `.daily/progress.sqlite`，下次启动时沿用。也可以在启动时用 `make run ARGS="-lang zh"` 或 `go run . -lang en` 设置并保存语言。

训练器优先从 `PATH` 查找 `zed`。在 macOS 上，还会自动查找 `/Applications/Zed.app` 和 `~/Applications/Zed.app` 内置的 CLI，无需另行将 CLI 加入 `PATH`。如果 Zed 装在其他位置，可运行 `go run . -zed "/path/to/Zed.app/Contents/MacOS/cli"`，把引号内的路径换成实际路径。[Zed macOS CLI 文档](https://zed.dev/docs/macos#installing-the-cli)

在 Windows 上，还会到当前用户和系统的常规 Zed 安装目录查找 `bin\Zed.exe`。如果 Zed 装在其他位置，可在 PowerShell 运行 `go run . -zed "C:\path with spaces\Zed\bin\Zed.exe"`，把引号内的路径换成实际路径。如果旧版训练器仍在运行，在它的终端按 `q` 退出，再运行 `make`。

进入题目就能看到编辑目标和完整参考按键。宽终端左侧是目标和按键，右侧是 Vim 用法和针对起始光标的提示。窄窗口按阅读顺序上下排列，可以用 `j/k` 滚动。在 Zed 中编辑并保存 Go 文件，达到目标后会自动进入下一题。

## 动手做第一题

1. 首次启动会打开 `.daily/001/lesson_001.go`。在 `const portt = 8080` 这一行，光标停在第二个 `t` 上。
2. 按 `Esc` 回到普通模式，再按 `x` 删除光标上的字符。
3. 输入 `:w`，按回车保存。这一行变成 `const port = 8080` 后，训练器记录第一题已通过，Zed 打开第二题。

**怎样算通过？** 训练器读取终端里所选题目已保存到磁盘的文件。只要内容符合目标，任何编辑方式都可以通过。训练器看不到 Zed 的其他标签、未保存的修改和实际按键。要切换题目，请在终端选题。单击另一个编辑器标签时，训练器仍检查原来选中的题。

比对时兼容 LF、CRLF 和一个可选的文件末尾换行。其余空格、缩进和空行都参与比对。修改起始代码后，如果还有差异，终端会提示第一处差异的行号。

## 终端快捷键

题目使用 Zed 默认 Vim 键位。训练器启动时会读取当前用户的 `keymap.json`（Windows 为 `%APPDATA%\Zed\keymap.json`，macOS/Linux 通常为 `~/.config/zed/keymap.json`）。遇到题库已知的普通模式键位冲突时，题目旁会说明该键在你的配置里做什么，并显示替代按法。修改键位后重启训练器即可刷新提示。[Zed 键位配置](https://zed.dev/docs/key-bindings)

底部优先显示你为「切换终端焦点」绑定的快捷键。例如 `Esc → g → t` 表示在编辑区按 Esc，再依次按 g 和 t。使用默认键位时，如果训练终端紧邻编辑区下方，按 `Esc`、`Ctrl+W`，松开后按 `↓`。焦点回到终端后，就可以使用下面的训练快捷键。

| 按键 | 用途 |
| --- | --- |
| `h` | 在较矮的窗口中直接跳到本题提示。 |
| `a` | 打开 Codex 指导面板，针对当前题目提问。 |
| `n` / `N` | 在练习页或题库按 `n` 打开当前题的下一题，按 `N` 打开上一题。首尾循环，已通过和未完成的题都能进入。切题会保留已保存的草稿和通过记录。 |
| `l` 或 `Tab` | 打开或关闭题目列表，按回车打开选中的题。 |
| 大写 `L`（Shift+L） | 在当前页面切换界面和题目的语言，自动保存选择。 |
| 数字 + 回车 | 按编号跳题，在训练页也可以直接输入。 |
| `j` / `k` 或上下键 | 滚动内容或移动选中项。`PgDn` / `PgUp` 用于翻页。 |
| `e` | 在 Zed 中重新打开所选题目，并将光标放回起点。 |
| `r` | 立即恢复当前题的起始代码，并清除本题的通过记录。 |
| `q` | 退出，下次启动时从所选题目继续。 |

## 通过 MCP 使用 Codex 指导

在仓库根目录运行以下命令，构建程序并安装项目级 MCP：

```sh
make mcp
codex mcp list
```

配置写入本项目的 `.codex/config.toml`，保留其他项目设置和 MCP 服务。该文件包含本机绝对路径，已加入 Git 忽略；更新源码或移动项目后重新运行 `make mcp`。Windows 使用已安装的 Make 运行同一命令，自动选择 `.exe` 文件。使用其他练习目录时，运行 `make mcp MCP_DIR="/absolute/path/to/practice"`，并让训练器的 `-dir` 指向同一目录。

用 `make` 或 `go run .` 启动训练器；已经运行的旧版需要退出后重新启动。注册后重新连接 MCP，或新开一个 Codex 对话。在训练终端按 `a`，输入问题后按回车，再对 Codex 说：**读取 Daily Vim 当前问题，并把指导回复到训练器。** 收到回复时，终端会显示提醒。按 `a` 阅读，`Ctrl+P` / `Ctrl+N` 查看历史问题，`PgUp` / `PgDn` 滚动，`Esc` 返回练习。问题和指导保留到本次训练器退出。

| MCP 接口 | 用途 |
| --- | --- |
| `daily_vim_get_context` | 读取最近尚未回复的问题或当前题目，包含已保存代码、内容版本、起始光标、适用快捷键和最近对话。传 `lesson_id` 读取当前保存内容，传 `request_id` 读取原问题快照。 |
| `daily_vim_check_answer` | 比对保存内容与目标，返回首个差异行，保留当前进度。 |
| `daily_vim_get_hint` | 按级别返回用法说明（1）、光标与操作提示（2）或完整参考按键（3），并记录本次会话已请求的提示。 |
| `daily_vim_get_progress` | 读取完成题号和各主题的完成情况。 |
| `daily_vim_reply` | 按原问题的 `session_id`、`request_id` 和 `revision` 发送指导。重复发送相同回复会返回同一回执。 |
| `daily_vim_submit_attempt` | 检查指定内容版本，记录正确答案并打开下一道未完成的题目。必须提供 `session_id`、`lesson_id` 和 `revision`。 |
| `daily_vim_add_lessons` | 向正在运行的本地题库追加 1–20 道中英双语练习，校验后持久保存，重复调用自动去重。必须提供当前 `session_id`。 |

训练器继续自动检查保存内容。检查特定答案时，使用上下文返回的 `lesson_id` 和 `revision`。延迟回复始终关联原问题；回复针对较早保存的内容或其他题目时，指导面板会显示说明。

MCP 可以读取已保存文件和题目起始光标；未保存内容、实时光标、Vim 模式和实际按键尚未接入。训练器通过带凭据的本机回环连接共享会话，临时凭据位于 `.daily/.mcp-session.json`，退出时删除。MCP 进程使用标准输入输出，与训练终端共用现有会话。[Codex MCP 文档](https://developers.openai.com/codex/mcp/)

## 通过 MCP 补充练习

可以直接对 Codex 说：**再补五道 gU、gu 和文本对象的练习。** Codex 先读取当前上下文，再调用 `daily_vim_add_lessons`，提供 `session_id` 和 `lessons` 数组。每道题包含稳定标识 `key`、`starter_code`、`target_code`、从 1 开始的光标 `line` 和 `column`、`suggested_keys`，以及 `en` / `zh` 两份说明。两种说明都包含 `title`、`topic`、`task`、`technique` 和 `hint`。可选的 `key_checks` 使用与内置题库一致的 key/action/alternative 格式，描述已知键位冲突。

训练器先校验整批题目，再一次性追加：检查光标位置、说明是否完整、起始和目标内容是否不同，以及目标代码的 Go 语法。工具不会执行提交的代码或参考按键；出题者仍需确认参考按键能到达目标，并适用于学员键位。每次最多 20 题、512 KiB。同一 `key` 与相同内容重复提交会返回原题号；内容变化需要新的 `key`。任何题目无效或与已有标识冲突，整批都不会追加。

新题立即出现在原题库末尾。工具返回题号后，在训练终端输入题号并按 `Enter` 就能打开。追加操作保留当前题目、已有草稿和完成记录。扩展题库保存在 `.daily/custom-lessons.json`，重启后仍可切换语言、自动验题和记录进度。文件记录原题库规模，防止题号漂移：如果启动时内置题库数量变化，会明确报错，而不会悄悄更改已有题号。此时应使用匹配的课程版本，或一并迁移扩展题库与进度。

## 课程与进度

前 100 题从模式切换、移动和文本对象开始，逐步练习搜索、行编辑、可视块、范围替换、寄存器、宏和 Go 代码重构。第 101–110 题补充 `gU`、`gu`、`g~`、整行大小写、计数范围、`g_`、`gg`、`gJ` 和 `gv`。

第 111–120 题集中练习寄存器：用 `"ap` / `"aP` 选择整行粘贴方向、用 b 保存标识符、同时保留 a/b 两份内容、在普通删除后取回命名副本、用 `"0p` 取回最近复制、用 `"_dd` / `"_di"` 保护副本、用 `"Ayy` 追加，以及组合计数剪切和清理。在训练终端输入 `111` 并按 `Enter` 即可开始。每道题的参考按键都会先建立需要的寄存器内容，不依赖前一题或其他应用预先复制的内容。[Vim 寄存器说明](https://neovim.io/doc/user/change/#registers)

[内嵌题库](internal/catalog/data/cases/)保存起始代码、目标代码、光标起点和参考按键。题目说明分别存放在[英文目录](internal/catalog/data/en/)和[中文目录](internal/catalog/data/zh/)。新增内置练习时，在这三组数据末尾追加同一个连续编号，然后从仓库根目录运行 `go test ./...`。如果只补充本地练习而不重新编译，使用 `daily_vim_add_lessons`。

如果系统能找到 `nvim`，测试会在临时文件中逐题回放标准按键和已收录的替代按法，检查编辑结果是否与目标代码一致。

每道题在 `.daily/` 下保留独立草稿。训练器通过 Ent 和纯 Go 的 SQLite 驱动，将当前题号和已完成的题号存入 `.daily/progress.sqlite`。从题目列表可以继续之前的草稿，也可以选中已完成的题并重置后再练一次。
