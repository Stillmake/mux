package tmux

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const listFormat = "#{session_name}|#{session_windows}|#{session_created}|#{session_attached}|#{pane_current_path}|#{session_activity}|#{pane_current_command}|#{pane_pid}|#{pane_dead}"

// ListSessions returns all tmux sessions sorted by attached status and recent activity.
func ListSessions() ([]Session, error) {
	return ListSessionsExcludingClient(0)
}

// ListSessionsExcludingClient ignores the app's control client when determining attachment.
func ListSessionsExcludingClient(clientPID int64) ([]Session, error) {
	return ListSessionsExcludingClientFunc(func() int64 { return clientPID })
}

// ListSessionsExcludingClientFunc is like ListSessionsExcludingClient, but
// resolves the control client's PID after list-sessions returns so a newly
// started control client that attached during list-sessions is never missed.
func ListSessionsExcludingClientFunc(getClientPID func() int64) ([]Session, error) {
	out, err := runner.Output("tmux", "list-sessions", "-F", listFormat)
	if err != nil {
		// tmux returns error when no server is running
		if strings.Contains(err.Error(), "exit status") {
			return nil, nil
		}
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, nil
	}

	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		s, err := parseLine(line)
		if err != nil {
			continue
		}
		sessions = append(sessions, s)
	}

	var clientPID int64
	if getClientPID != nil {
		clientPID = getClientPID()
	}
	if clientPID != 0 {
		clients, err := runner.Output("tmux", "list-clients", "-F", "#{client_pid}|#{session_name}")
		if err == nil {
			prefix := strconv.FormatInt(clientPID, 10) + "|"
			for _, line := range strings.Split(string(clients), "\n") {
				if strings.HasPrefix(line, prefix) {
					name := strings.TrimPrefix(line, prefix)
					for i := range sessions {
						if sessions[i].Name == name {
							sessions[i].Attached = sessions[i].attachedCount > 1
						}
					}
					break
				}
			}
		}
	}

	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Attached != sessions[j].Attached {
			return sessions[i].Attached
		}
		return sessions[i].Activity.After(sessions[j].Activity)
	})

	return sessions, nil
}

func parseLine(line string) (Session, error) {
	parts := strings.SplitN(line, "|", 9)
	if len(parts) < 8 {
		return Session{}, fmt.Errorf("unexpected format: %s", line)
	}

	windows, _ := strconv.Atoi(parts[1])
	createdUnix, _ := strconv.ParseInt(parts[2], 10, 64)
	attached, _ := strconv.Atoi(parts[3])
	activityUnix, _ := strconv.ParseInt(parts[5], 10, 64)
	panePID, _ := strconv.Atoi(parts[7])
	paneDead := len(parts) >= 9 && parts[8] == "1"

	activeCommand := resolveCommand(panePID, parts[6])
	gitInfo := LookupGitInfo(parts[4])

	return Session{
		Name:          parts[0],
		WindowCount:   windows,
		Created:       time.Unix(createdUnix, 0),
		Activity:      time.Unix(activityUnix, 0),
		Attached:      attached > 0,
		attachedCount: attached,
		Directory:     parts[4],
		ActiveCommand: activeCommand,
		PanePID:       panePID,
		PaneDead:      paneDead,
		GitBranch:     gitInfo.Branch,
		IsWorktree:    gitInfo.IsWorktree,
	}, nil
}

// CreateSession creates a new detached tmux session with the given name.
func CreateSession(name string) error {
	return runner.Run("tmux", "new-session", "-d", "-s", name)
}

// CreateSessionWithDir creates a new detached tmux session starting in the given directory.
func CreateSessionWithDir(name, dir string) error {
	return runner.Run("tmux", "new-session", "-d", "-s", name, "-c", dir)
}

// KillSession destroys the tmux session with the given name.
func KillSession(name string) error {
	return runner.Run("tmux", "kill-session", "-t", name)
}

// RenameSession renames a tmux session from oldName to newName.
func RenameSession(oldName, newName string) error {
	return runner.Run("tmux", "rename-session", "-t", oldName, newName)
}
