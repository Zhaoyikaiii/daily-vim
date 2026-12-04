# Daily Vim 中文使用指南

[English guide](README.md)

在 Zed 的 Vim 模式里练习 100 个 Go 编辑任务。终端显示题目，你在 Zed 里修改代码。保存的文本符合目标时，训练器记录进度，Zed 自动打开下一道未完成的题并将光标放到起点。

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

**怎样算通过？** 训练器读取终端里所选题目已保存到磁盘的文件。只要内容符合目标，任何编辑方式都可以通过。训练器看不到 Zed 的其他标签和未保存的修改；启用下方独立录制器后才能获取实际按键。要切换题目，请在终端选题。单击另一个编辑器标签时，训练器仍检查原来选中的题。

比对时兼容 LF、CRLF 和一个可选的文件末尾换行。其余空格、缩进和空行都参与比对。修改起始代码后，如果还有差异，终端会提示第一处差异的行号。

## 终端快捷键

题目使用 Zed 默认 Vim 键位。训练器启动时会读取当前用户的 `keymap.json`（Windows 为 `%APPDATA%\Zed\keymap.json`，macOS/Linux 通常为 `~/.config/zed/keymap.json`）。遇到题库已知的普通模式键位冲突时，题目旁会说明该键在你的配置里做什么，并显示替代按法。修改键位后重启训练器即可刷新提示。[Zed 键位配置](https://zed.dev/docs/key-bindings)

底部优先显示你为「切换终端焦点」绑定的快捷键。例如 `Esc → g → t` 表示在编辑区按 Esc，再依次按 g 和 t。使用默认键位时，如果训练终端紧邻编辑区下方，按 `Esc`、`Ctrl+W`，松开后按 `↓`。焦点回到终端后，就可以使用下面的训练快捷键。

| 按键 | 用途 |
| --- | --- |
| `h` | 在较矮的窗口中直接跳到本题提示。 |
| `a` | 打开 Codex 指导面板，针对当前题目提问。 |
| 大写 `R` | 开始或停止当前题目的 Zed 按键录制（macOS）。 |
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
| `daily_vim_list_attempts` | 按题号列出已保存的录制，训练器退出后仍可读取。 |
| `daily_vim_get_attempt` | 读取起止保存内容、快捷键、按键统计、重复段和数据限制。 |
| `daily_vim_get_trace` | 按 `after_seq` 和 `limit` 分页读取带时间的原始输入事件。 |

训练器继续自动检查保存内容。检查特定答案时，使用上下文返回的 `lesson_id` 和 `revision`。延迟回复始终关联原问题；回复针对较早保存的内容或其他题目时，指导面板会显示说明。

MCP 的题目上下文可以读取已保存文件和题目起始光标；实际按键可通过下方的独立录制器提供。未保存内容、实时光标和 Vim 模式无法直接观测。训练器通过带凭据的本机回环连接共享会话，临时凭据位于 `.daily/.mcp-session.json`，退出时删除。MCP 进程使用标准输入输出，与训练终端共用现有会话。[Codex MCP 文档](https://developers.openai.com/codex/mcp/)

## 使用官方 Zed 录制按键（macOS，实验功能）

在项目根目录运行：

```sh
make recorder mcp
```

这会使用系统的 Swift 编译器构建独立的 `Daily Vim Recorder.app`，写入 `.daily/bin/`，并更新项目 MCP 配置。需要 Go 与 Xcode Command Line Tools。继续使用官方 Zed 安装包。

启动或重启训练器后，在练习终端按大写 `R`。首次使用时，在 macOS「系统设置 → 隐私与安全性 → 输入监控」允许 Daily Vim Recorder，再按 `R` 重试。等待菜单栏出现红色 `● Vim` 后返回编辑区操作。再次按 `R` 或点击菜单栏的 `Stop Recording` 可以结束；保存正确答案、切题、重置或退出训练器也会结束当前录制。完成题目需要先按 `r` 重置，才能录制新的一次尝试。

录制范围是 **Zed 进程**，包含编辑区、搜索框、Agent 输入框和内嵌终端。录制期间切换到其他应用会暂停，回到 Zed 后继续。工具无法确认 Zed 内部焦点，不应在录制期间输入与练习无关的敏感内容。此范围会随录制一起提供给 Codex。

每次录制在 `.daily/recordings/<attempt_id>/` 保存原始事件、起止保存内容和快捷键快照，目录及文件仅当前用户可读。它们不会提交到 Git。保存边界之后的事件会从 MCP 轨迹和统计中排除，原始日志仍保留，方便定位边界问题。训练器意外退出、来不及写完元数据时，MCP 会从录制器的结束事件恢复边界并标注元数据不完整，此时可能没有结束内容快照。

可以对 Codex 说：**读取第 1 题最新一次录制，说明哪些操作可以简化，并区分直接观测与推断。** Codex 可读取总按键事件、长按重复、应用外暂停、鼠标点击、连续相同组合键及分段轨迹。相同按键连续出现也可能是在插入文字，统计本身不判定低效。

这里记录的是系统交给 Zed 的原始输入事件，`text` 是键盘事件携带的 Unicode 字符串。实际光标、Vim 模式、输入法提交、补全、格式化和宏展开均未直接观测。参考起始光标来自题库。遇到鼠标、粘贴、事件中断或不完整写入时，MCP 会附带数据限制；未经对应环境回放验证的替代按法只能作为建议。

排查权限时，可以运行 `.daily/bin/"Daily Vim Recorder.app"/Contents/MacOS/DailyVimRecorder --check`，它只返回权限状态，不启动监听。用其他练习目录启动训练器时，录制随 `-dir` 保存；用 `-recorder-app` 可以指定独立应用的位置。

## 课程与进度

每 10 题进入一个新阶段，从模式切换、移动和文本对象开始，逐步练习搜索、行编辑、可视块、范围替换、寄存器和宏，最后用于 Go 代码重构。

[内嵌题库](internal/catalog/data/cases/)保存起始代码、目标代码、光标起点和参考按键。题目说明分别存放在[英文目录](internal/catalog/data/en/)和[中文目录](internal/catalog/data/zh/)。新增练习时，在这三组数据末尾追加同一个连续编号，然后从仓库根目录运行 `go test ./...`。

如果系统能找到 `nvim`，测试会在临时文件中逐题回放标准按键和已收录的替代按法，检查编辑结果是否与目标代码一致。

每道题在 `.daily/` 下保留独立草稿。训练器通过 Ent 和纯 Go 的 SQLite 驱动，将当前题号和已完成的题号存入 `.daily/progress.sqlite`。从题目列表可以继续之前的草稿，也可以选中已完成的题并重置后再练一次。
