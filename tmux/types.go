// Package tmux provides functions for managing tmux sessions,
// capturing pane output, and detecting running processes.
package tmux

import "time"

// Session represents a tmux session with its metadata and state.
type Session struct {
	Name          string
	WindowCount   int // total window count reported by list-sessions
	Created       time.Time
	Activity      time.Time
	Attached      bool
	attachedCount int
	Directory     string
	ActiveCommand string
	PanePID       int
	PaneDead      bool   // true if the active pane has exited (remain-on-exit)
	GitBranch     string // current git branch, empty if not a git repo
	IsWorktree    bool   // true if Directory is a linked git worktree
}
