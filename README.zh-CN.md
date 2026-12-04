# mux

[English](README.md) | [한국어](README.ko.md) | 简体中文

**在 AI CLI 会话之间切换，保持工作流畅。**

在一个会话中使用 Claude，另一个会话中使用 Codex，同时运行开发服务器？mux 让你一眼查看各个 tmux 会话的实时输出、识别正在运行的 AI 工具，并快速切换。

![演示](assets/demo.gif)

## 安装

```bash
# 选择一种安装方式
curl -sSL https://raw.githubusercontent.com/Stillmake/mux/main/install.sh | bash
# 或
brew install stillmake/tap/mux
# 或
go install github.com/Stillmake/mux/cmd/mux@latest
```

## 解决的问题

同时使用多个 AI 工具和开发服务器时，tmux 的 `choose-session` 能列出会话名称，却不能直接显示每个会话中的工作状态。mux 在切换前展示会话输出，方便你找到需要处理的任务。

## 功能

- **实时预览**：切换前查看选中会话的终端输出。
- **AI CLI 检测**：识别 Claude、Codex、Aider、Gemini、OpenCode、Copilot、Amp、Qwen、Kiro 和 Goose，并显示标签。
- **Git 分支和 worktree**：显示会话所在的 Git 分支，区分关联的 worktree。
- **用量与费用**：读取 Claude Code 的会话日志，显示 token 用量和估算费用。
- **弹出窗口**：通过快捷键在 tmux 中打开 mux，无需离开当前工作。
- **键盘和鼠标操作**：浏览、筛选、排序和调整面板宽度，也可以从预览面板关闭会话。

## 使用

运行 `mux` 打开会话管理器。使用 `j` / `k` 导航，`Enter` 进入会话，`q` 退出。

![截图](assets/screenshot.png)

左侧显示会话、AI 标签和 Git 分支；右侧实时预览选中会话的终端输出。

### 弹出窗口

```bash
# 设置快捷键（执行一次）
mux setup-keybind          # 默认 prefix + m
mux setup-keybind Space    # 或使用其他按键

# 重新加载 tmux 配置
tmux source-file ~/.tmux.conf
```

也可以使用 `mux popup` 手动打开。弹出窗口需要 tmux 3.2 或更高版本。

### 状态栏

将以下配置加入 `~/.tmux.conf`，在状态栏显示 AI 会话摘要：

```bash
set -g status-right '#(mux status)'
```

存在 AI 会话时，`mux status` 会输出类似 `Claude Codex` 的摘要。

### 配合 skimd 使用

可以配合 [skimd](https://github.com/lunemis/skimd) 在 tmux 中查看 AI 生成的 Markdown 文档：

- `prefix+m` → **mux**：切换会话
- `prefix+v` → **skimd**：浏览文档

### 快捷键

| 按键 | 操作 |
|---|---|
| `j` / `k` | 向下 / 向上移动 |
| `g` / `G` | 跳到首项 / 末项 |
| `Enter` | 进入选中的会话 |
| `n` | 新建会话 |
| `r` | 重命名会话 |
| `x` | 删除会话，需确认 |
| `/` | 按名称或路径筛选 |
| `s` / 点击 `Sort` | 切换排序方式 |
| `-` / `+` | 缩小 / 放大左侧列表 |
| `Esc` | 清除筛选或取消操作 |
| `q` | 退出 |

排序方式和面板比例保存在 `$XDG_STATE_HOME/mux/state.stillmake.json`；默认路径为 `~/.local/state/mux/state.stillmake.json`。

## 系统要求

- tmux（弹出窗口需要 3.2 或更高版本）
- Linux 或 macOS

## 参与贡献

请参阅 [CONTRIBUTING.md](CONTRIBUTING.md)。

如需使用当前 tmux 会话重新生成演示 GIF 和截图，安装 VHS、ttyd、ffmpeg 和 Chrome 或 Chromium，然后运行 `scripts/record-demo.sh`。录制内容可能包含会话名称、路径和终端输出。脚本使用临时状态目录，不会修改已保存的排序方式和面板比例。

## 许可证

[MIT](LICENSE)

## 发布

在 macOS 上运行 `scripts/release.sh vMAJOR.MINOR.PATCH`，完成 macOS 二进制签名和公证、发布版本并更新 `stillmake/homebrew-tap`。脚本使用 `sm` asc 配置（可通过 `ASC_PROFILE` 覆盖）和 Developer ID Application 签名身份。
