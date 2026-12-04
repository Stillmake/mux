package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/Stillmake/mux/tmux"
	"github.com/charmbracelet/lipgloss"
)

func renderPreview(session *tmux.Session, captured string, width, height int, tokenUsage *tmux.TokenUsage, confirming bool, hoverButton int) string {
	innerWidth := width - 2
	innerHeight := height - 2

	if session == nil {
		lines := make([]string, innerHeight)
		mid := innerHeight / 2
		msg := "No session selected"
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
	buttons := " × "
	if confirming {
		buttons = " Yes  No "
	}
	if innerWidth < lipgloss.Width(buttons) {
		buttons = ""
	}
	nameWidth := innerWidth - lipgloss.Width(buttons)
	name := session.Name
	if nameWidth >= 2 {
		name = "[" + strings.TrimRight(padOrTruncate(name, nameWidth-2), " ") + "]"
	}
	nameLine := titleStyle.Render(padOrTruncate(name, nameWidth))
	if buttons != "" {
		if confirming {
			yesStyle, noStyle := errorStyle, helpStyle
			if hoverButton == 2 {
				yesStyle = yesStyle.Reverse(true)
			} else if hoverButton == 3 {
				noStyle = noStyle.Reverse(true)
			}
			nameLine += yesStyle.Render(" Yes ") + noStyle.Render(" No ")
		} else {
			buttonStyle := errorStyle
			if hoverButton == 1 {
				buttonStyle = buttonStyle.Reverse(true)
			}
			nameLine += buttonStyle.Render(buttons)
		}
	}
	// Header: build text first, append styled suffixes after padding
	// to prevent ANSI codes and ambiguous-width icons from clipping.
	badge := aiLabelPlain(session.ActiveCommand)

	branchInfo := ""
	branchStyled := ""
	if session.GitBranch != "" {
		prefix := "⌥"
		if session.IsWorktree {
			prefix = "⌥⌥"
		}
		branchText := prefix + " " + session.GitBranch
		branchInfo = "  " + branchText
		branchStyled = "  " + lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Render(branchText)
	}

	headerText := shortenPath(session.Directory)
	headerWidth := innerWidth - len(badge.text) - badge.extraWidth - len(branchInfo)
	if headerWidth < 10 {
		headerWidth = 10
	}
	headerPadded := padOrTruncate(headerText, headerWidth)

	headerStyled := lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render(headerPadded) + badge.styled + branchStyled
	separator := lipgloss.NewStyle().Foreground(colorBorder).Render(
		strings.Repeat("─", innerWidth))

	// Token usage line (optional)
	var tokenLine string
	if tokenUsage != nil && innerHeight >= 5 {
		tokenLine = formatTokenLine(tokenUsage, innerWidth)
	}

	// Available lines for content after the header, dividers, and optional token line.
	headerLines := 4
	if tokenLine != "" {
		headerLines = 5
	}
	contentLines := max(0, innerHeight-headerLines)

	capLines := strings.Split(captured, "\n")
	// Keep last N lines (most recent output)
	if len(capLines) > contentLines {
		capLines = capLines[len(capLines)-contentLines:]
	}

	// Build all lines: name, divider, details, [token], divider, then content.
	allLines := make([]string, innerHeight)
	lineIdx := 0
	allLines[lineIdx] = nameLine
	lineIdx++
	if lineIdx < innerHeight {
		allLines[lineIdx] = separator
		lineIdx++
	}
	if lineIdx >= innerHeight {
		return drawBorder(strings.Join(allLines, "\n"), width, innerHeight)
	}
	allLines[lineIdx] = headerStyled
	lineIdx++
	if tokenLine != "" {
		allLines[lineIdx] = tokenLine
		lineIdx++
	}
	if lineIdx < innerHeight {
		allLines[lineIdx] = separator
		lineIdx++
	}
	for i := 0; i < contentLines; i++ {
		if i < len(capLines) {
			allLines[lineIdx+i] = padOrTruncate(capLines[i], innerWidth)
		} else {
			allLines[lineIdx+i] = strings.Repeat(" ", innerWidth)
		}
	}

	content := strings.Join(allLines, "\n")
	return drawBorder(content, width, innerHeight)
}

// labelInfo holds both the styled and plain-text versions of a badge,
// plus extra width to compensate for ambiguous-width Unicode characters
// that terminals render as 2 cells but ansi.StringWidth measures as 1.
type labelInfo struct {
	text       string // plain text for width calculation (e.g. "  ✦ claude")
	styled     string // ANSI-styled version for display
	extraWidth int    // extra cells for ambiguous-width chars (1 per icon)
}

func aiLabelPlain(cmd string) labelInfo {
	tool, ok := tmux.LookupAITool(cmd)
	if !ok {
		return labelInfo{}
	}
	text := "  " + tool.Name
	styled := "  " + lipgloss.NewStyle().Foreground(lipgloss.Color(tool.Color)).Bold(true).Render(tool.Name)
	return labelInfo{text: text, styled: styled, extraWidth: 0}
}

func formatTokenLine(u *tmux.TokenUsage, width int) string {
	text := fmt.Sprintf("  %s in / %s out  ~$%.2f",
		tmux.FormatTokens(u.InputTokens),
		tmux.FormatTokens(u.OutputTokens),
		u.TotalCost)
	styled := lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Render(
		padOrTruncate(text, width))
	return styled
}

var cachedHomeDir, _ = os.UserHomeDir()

func shortenPath(path string) string {
	if cachedHomeDir != "" && strings.HasPrefix(path, cachedHomeDir) {
		path = "~" + path[len(cachedHomeDir):]
	}
	if len(path) > maxPathDisplay {
		path = "..." + path[len(path)-maxPathDisplay+3:]
	}
	return path
}
