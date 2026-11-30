package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Stillmake/mux/tmux"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const sessionRowHeight = 2

var (
	rowSelectedTopStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorCursor).
				Background(colorSelected)
	rowSelectedSubStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#C4B5FD")).
				Background(colorSelected)
	rowNormalTopStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#9CA3AF"))
	rowNormalSubStyle = lipgloss.NewStyle().
				Foreground(colorMuted)
	rowSelectedDeadStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorDanger).
				Background(colorSelected)
	rowNormalDeadStyle = lipgloss.NewStyle().
				Foreground(colorDanger)
)

// renderSessionList renders the session list where each session occupies two
// lines: name/age/AI badge on top, working directory and git branch below.
func renderSessionList(sessions []tmux.Session, cursor int, filter string, width, height int) string {
	innerWidth := width - 2 // border chars
	innerHeight := height - 2

	if len(sessions) == 0 {
		msg := "No tmux sessions found"
		if filter != "" {
			msg = fmt.Sprintf("No match: \"%s\"", filter)
		}
		lines := make([]string, innerHeight)
		mid := innerHeight / 2
		for i := range lines {
			if i == mid {
				lines[i] = padOrTruncate(centerText(msg, innerWidth), innerWidth)
			} else {
				lines[i] = strings.Repeat(" ", innerWidth)
			}
		}
		content := strings.Join(lines, "\n")
		return drawBorder(content, width, innerHeight)
	}

	if cursor < 0 {
		cursor = 0
	} else if cursor >= len(sessions) {
		cursor = len(sessions) - 1
	}

	visibleSessions := innerHeight / sessionRowHeight
	if visibleSessions < 1 {
		visibleSessions = 1
	}
	startIdx := 0
	if cursor >= visibleSessions {
		startIdx = cursor - visibleSessions + 1
	}

	lines := make([]string, 0, innerHeight)
	for idx := startIdx; idx < len(sessions) && len(lines) < innerHeight; idx++ {
		for _, l := range formatSessionRows(sessions[idx], idx == cursor, innerWidth) {
			if len(lines) >= innerHeight {
				break
			}
			lines = append(lines, l)
		}
	}
	for len(lines) < innerHeight {
		lines = append(lines, strings.Repeat(" ", innerWidth))
	}

	content := strings.Join(lines, "\n")
	return drawBorder(content, width, innerHeight)
}

func formatSessionRows(s tmux.Session, selected bool, width int) []string {
	status := "○"
	if s.Attached {
		status = "*"
	}

	ago := timeAgo(s.Created)
	icon, iconColor := commandIconPlain(s.ActiveCommand)

	// Right suffix on line 1: optional AI icon + creation age, right-aligned.
	rightPlain := " " + ago
	if iconColor != "" {
		rightPlain = " " + icon + " " + ago
	}
	rightWidth := ansi.StringWidth(rightPlain)

	// Left prefix on line 1: status marker + session name using all remaining width.
	prefix := status + " "
	nameBudget := width - ansi.StringWidth(prefix) - rightWidth
	name := s.Name
	if nameBudget > 0 && ansi.StringWidth(name) > nameBudget {
		if nameBudget > 3 {
			name = ansi.Truncate(name, nameBudget-3, "") + "..."
		} else {
			name = ansi.Truncate(name, nameBudget, "")
		}
	}
	leftPlain := prefix + name
	gap := width - ansi.StringWidth(leftPlain) - rightWidth
	if gap < 0 {
		gap = 0
	}

	subStyled := renderSessionMeta(s, selected, width)

	if selected {
		var topStyled string
		if iconColor != "" {
			iconStyle := lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(iconColor)).
				Background(colorSelected)
			topStyled = rowSelectedTopStyle.Render(leftPlain+strings.Repeat(" ", gap)+" ") +
				iconStyle.Render(icon) +
				rowSelectedTopStyle.Render(" "+ago)
		} else {
			topStyled = rowSelectedTopStyle.Render(leftPlain + strings.Repeat(" ", gap) + rightPlain)
		}
		return []string{topStyled, subStyled}
	}

	var topStyled string
	if iconColor != "" {
		iconStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(iconColor))
		topStyled = rowNormalTopStyle.Render(leftPlain+strings.Repeat(" ", gap)+" ") +
			iconStyle.Render(icon) +
			rowNormalTopStyle.Render(" "+ago)
	} else {
		topStyled = rowNormalTopStyle.Render(leftPlain + strings.Repeat(" ", gap) + rightPlain)
	}
	return []string{topStyled, subStyled}
}

// renderSessionMeta renders the second line of a session item: indented working
// directory, git branch, and an optional [dead] tag when the pane has exited.
func renderSessionMeta(s tmux.Session, selected bool, width int) string {
	const indent = "  "
	const deadTag = "[dead]"

	subStyle := rowNormalSubStyle
	deadStyle := rowNormalDeadStyle
	if selected {
		subStyle = rowSelectedSubStyle
		deadStyle = rowSelectedDeadStyle
	}

	avail := width - len(indent)
	if avail <= 0 {
		return subStyle.Render(strings.Repeat(" ", max(0, width)))
	}

	branchText := ""
	if s.GitBranch != "" {
		prefix := "⌥"
		if s.IsWorktree {
			prefix = "⌥⌥"
		}
		branchText = prefix + " " + s.GitBranch
	}

	reserved := 0
	if branchText != "" {
		reserved += ansi.StringWidth(branchText) + 2
	}
	if s.PaneDead {
		reserved += len(deadTag) + 2
	}

	dirText := ""
	if s.Directory != "" {
		dirBudget := avail - reserved
		if dirBudget > 4 {
			dirText = shortenPathTo(s.Directory, dirBudget)
		}
	}

	var left string
	switch {
	case dirText != "" && branchText != "":
		left = indent + dirText + "  " + branchText
	case dirText != "":
		left = indent + dirText
	case branchText != "":
		left = indent + branchText
	}

	if !s.PaneDead {
		return subStyle.Render(padOrTruncate(left, width))
	}

	prefix := indent
	if left != "" {
		prefix = left + "  "
	}
	prefixWidth := ansi.StringWidth(prefix)
	if prefixWidth+len(deadTag) > width {
		prefix = padOrTruncate(prefix, max(0, width-len(deadTag)))
		prefixWidth = ansi.StringWidth(prefix)
	}
	trailing := width - prefixWidth - len(deadTag)
	if trailing < 0 {
		trailing = 0
	}
	return subStyle.Render(prefix) + deadStyle.Render(deadTag) + subStyle.Render(strings.Repeat(" ", trailing))
}

func shortenPathTo(path string, maxWidth int) string {
	if cachedHomeDir != "" && strings.HasPrefix(path, cachedHomeDir) {
		path = "~" + path[len(cachedHomeDir):]
	}
	if maxWidth > 3 && len(path) > maxWidth {
		return "..." + path[len(path)-maxWidth+3:]
	}
	return path
}

// commandIconPlain returns the display name and color for known AI CLIs.
// Returns empty strings for non-AI commands.
func commandIconPlain(cmd string) (label string, color string) {
	if tool, ok := tmux.LookupAITool(cmd); ok {
		return tool.Name, tool.Color
	}
	return "", ""
}

func centerText(s string, width int) string {
	pad := (width - len(s)) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + s
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%3ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%3dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%3dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%3dd", int(d.Hours()/24))
	}
}
