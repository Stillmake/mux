# mux

[English](README.md) | [한국어](README.ko.md) | 简体中文

**用于管理 tmux 会话的 TUI，支持实时预览和 AI agent 检测。**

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

使用 AI 辅助开发时，你可能同时运行多个会话：

- **会话 1**：Claude Code 开发功能
- **会话 2**：Codex 审查测试
- **会话 3**：开发服务器运行应用
- **会话 4**：另一个 Claude 会话重构模块

tmux 内置的 `choose-session` 只能列出名称，无法直接看出哪个 Claude 会话在等待输入、哪个仍在运行。mux 让你在切换前查看会话内容：

- 预览会话输出。
- 识别 Claude、Codex、Gemini 等 AI agent。
- 显示 Git 分支并区分 worktree。
- 查看 Claude Code 的 token 用量和估算费用。
- 在 tmux 弹出窗口中打开 mux。
- 使用键盘导航和筛选；使用键盘或鼠标排序、调整宽度和关闭会话。

## 使用

运行 `mux` 打开会话管理器。如需在 tmux 弹出窗口中打开，请设置快捷键并重新加载配置：

```bash
mux setup-keybind              # prefix + m
tmux source-file ~/.tmux.conf
```

也可以运行 `mux popup` 直接打开。弹出窗口需要 tmux 3.2+。

如需在 tmux 状态栏显示 AI agent，将以下内容添加到 `~/.tmux.conf`：

```tmux
set -g status-right '#(mux status)'
```

### 快捷键

| 按键 | 操作 |
|---|---|
| `j` / `k` | 向下 / 向上移动 |
| `g` / `G` | 跳到首项 / 末项 |
| `Enter` | 进入选中的会话 |
| `n` | 新建会话 |
| `r` | 重命名会话 |
| `x` | 删除会话（需确认） |
| `/` | 按名称或路径筛选 |
| `s` / 点击 `Sort` | 切换排序方式（名称 / 活动时间 / 创建时间 ↑ / ↓） |
| `-` / `+` | 缩小 / 放大左侧列表 |
| `Esc` | 清除筛选 / 取消 |
| `q` | 退出 |

排序方式和面板比例保存在 `$XDG_STATE_HOME/mux/state.stillmake.json`（默认路径为 `~/.local/state/mux/state.stillmake.json`）。

## 系统要求

- tmux（弹出窗口需要 3.2+）
- Linux 或 macOS

## 参与贡献

请参阅 [CONTRIBUTING.md](CONTRIBUTING.md)。

如需使用当前 tmux 会话重新生成演示 GIF 和截图，安装 VHS、ttyd、ffmpeg 和 Chrome 或 Chromium，然后运行 `scripts/record-demo.sh`。录制内容可能包含会话名称、路径和终端输出。脚本使用临时状态目录，不会修改已保存的排序方式和面板比例。

## 许可证

[MIT](LICENSE)

## 发布

在 macOS 上运行 `scripts/release.sh vMAJOR.MINOR.PATCH`，完成 macOS 二进制签名、公证和版本发布，并更新 `stillmake/homebrew-tap`。脚本使用 `sm` asc 配置（可通过 `ASC_PROFILE` 覆盖）和 Developer ID Application 签名身份。
