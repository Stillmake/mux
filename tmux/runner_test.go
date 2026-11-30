package tmux

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// mockRunner records calls and returns pre-configured responses.
type mockRunner struct {
	outputs map[string]mockResult
	runs    []string
}

type mockResult struct {
	out []byte
	err error
}

func newMockRunner() *mockRunner {
	return &mockRunner{outputs: make(map[string]mockResult)}
}

func (m *mockRunner) key(name string, args ...string) string {
	return name + " " + strings.Join(args, " ")
}

func (m *mockRunner) OnOutput(out []byte, err error, name string, args ...string) {
	m.outputs[m.key(name, args...)] = mockResult{out: out, err: err}
}

func (m *mockRunner) Output(name string, args ...string) ([]byte, error) {
	k := m.key(name, args...)
	if r, ok := m.outputs[k]; ok {
		return r.out, r.err
	}
	return nil, fmt.Errorf("mock: unexpected call: %s", k)
}

func (m *mockRunner) Run(name string, args ...string) error {
	m.runs = append(m.runs, m.key(name, args...))
	return nil
}

func withMock(t *testing.T, fn func(m *mockRunner)) {
	t.Helper()
	m := newMockRunner()
	old := runner
	SetRunner(m)
	// Clear command cache to avoid cross-test interference
	cmdCacheMu.Lock()
	cmdCache = make(map[int]cachedCommand)
	cmdCacheMu.Unlock()
	defer func() { runner = old }()
	fn(m)
}

func TestListSessionsWithMock(t *testing.T) {
	withMock(t, func(m *mockRunner) {
		now := time.Now().Unix()
		line1 := fmt.Sprintf("dev|2|%d|1|/home/user/dev|%d|bash|100", now-3600, now-60)
		line2 := fmt.Sprintf("ai|1|%d|0|/home/user/ai|%d|claude|200", now-7200, now-120)
		out := line1 + "\n" + line2

		// Mock the list-sessions call
		m.OnOutput([]byte(out), nil, "tmux", "list-sessions", "-F", listFormat)
		// Mock resolveCommand calls — pgrep returns nothing (so rawCmd is used)
		m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "100")
		m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "200")

		sessions, err := ListSessions()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(sessions) != 2 {
			t.Fatalf("expected 2 sessions, got %d", len(sessions))
		}
		// Attached sessions first
		if sessions[0].Name != "dev" {
			t.Errorf("expected first session 'dev', got %q", sessions[0].Name)
		}
	})
}

func TestListSessionsExcludingClient(t *testing.T) {
	t.Run("sole control client marks session detached", func(t *testing.T) {
		withMock(t, func(m *mockRunner) {
			now := time.Now().Unix()
			// monitored session has attached=1 (only our control client), more recent activity
			line1 := fmt.Sprintf("monitored|1|%d|1|/tmp/mon|%d|bash|100", now-3600, now-10)
			// real session has attached=1 (real user), older activity
			line2 := fmt.Sprintf("real|1|%d|1|/tmp/real|%d|zsh|200", now-3600, now-60)

			m.OnOutput([]byte(line1+"\n"+line2), nil, "tmux", "list-sessions", "-F", listFormat)
			m.OnOutput([]byte("999|monitored\n123|real\n"), nil, "tmux", "list-clients", "-F", "#{client_pid}|#{session_name}")
			m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "100")
			m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "200")

			sessions, err := ListSessionsExcludingClient(999)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(sessions) != 2 {
				t.Fatalf("expected 2 sessions, got %d", len(sessions))
			}
			if sessions[0].Name != "real" || !sessions[0].Attached {
				t.Errorf("expected 'real' attached first, got %+v", sessions[0])
			}
			if sessions[1].Name != "monitored" || sessions[1].Attached {
				t.Errorf("expected 'monitored' detached second, got %+v", sessions[1])
			}
		})
	})

	t.Run("multiple clients keep session attached", func(t *testing.T) {
		withMock(t, func(m *mockRunner) {
			now := time.Now().Unix()
			line := fmt.Sprintf("shared|1|%d|2|/tmp/shared|%d|bash|100", now-3600, now-10)

			m.OnOutput([]byte(line), nil, "tmux", "list-sessions", "-F", listFormat)
			m.OnOutput([]byte("999|shared\n123|shared\n"), nil, "tmux", "list-clients", "-F", "#{client_pid}|#{session_name}")
			m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "100")

			sessions, err := ListSessionsExcludingClient(999)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(sessions) != 1 || !sessions[0].Attached {
				t.Errorf("expected 'shared' to remain attached, got %+v", sessions)
			}
		})
	})

	t.Run("list-clients error falls back gracefully", func(t *testing.T) {
		withMock(t, func(m *mockRunner) {
			now := time.Now().Unix()
			line := fmt.Sprintf("dev|1|%d|1|/tmp/dev|%d|bash|100", now-3600, now-10)

			m.OnOutput([]byte(line), nil, "tmux", "list-sessions", "-F", listFormat)
			m.OnOutput(nil, fmt.Errorf("list-clients failed"), "tmux", "list-clients", "-F", "#{client_pid}|#{session_name}")
			m.OnOutput(nil, fmt.Errorf("no children"), "pgrep", "-P", "100")

			sessions, err := ListSessionsExcludingClient(999)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(sessions) != 1 || !sessions[0].Attached {
				t.Errorf("expected fallback attached=true, got %+v", sessions)
			}
		})
	})
}

func TestResolveCommandWithMock(t *testing.T) {
	withMock(t, func(m *mockRunner) {
		// pgrep returns child PIDs
		m.OnOutput([]byte("42\n43\n"), nil, "pgrep", "-P", "100")
		// ps for PID 42 returns bash
		m.OnOutput([]byte("/bin/bash\n"), nil, "ps", "-o", "args=", "-p", "42")
		// ps for PID 43 returns claude
		m.OnOutput([]byte("/usr/local/bin/claude --help\n"), nil, "ps", "-o", "args=", "-p", "43")

		result := resolveCommand(100, "bash")
		if result != "claude" {
			t.Errorf("expected 'claude', got %q", result)
		}
	})
}

func TestCapturePaneWithMock(t *testing.T) {
	withMock(t, func(m *mockRunner) {
		m.OnOutput([]byte("hello world\n\n"), nil, "tmux", "capture-pane", "-t", "test-session", "-p", "-e")

		content, err := CapturePane("test-session")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if content != "hello world" {
			t.Errorf("expected 'hello world', got %q", content)
		}
	})
}

func TestCreateSessionWithMock(t *testing.T) {
	withMock(t, func(m *mockRunner) {
		if err := CreateSession("new-sess"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(m.runs) != 1 {
			t.Fatalf("expected 1 run call, got %d", len(m.runs))
		}
		expected := "tmux new-session -d -s new-sess"
		if m.runs[0] != expected {
			t.Errorf("expected %q, got %q", expected, m.runs[0])
		}
	})
}

func TestKillSessionWithMock(t *testing.T) {
	withMock(t, func(m *mockRunner) {
		if err := KillSession("old-sess"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := "tmux kill-session -t old-sess"
		if m.runs[0] != expected {
			t.Errorf("expected %q, got %q", expected, m.runs[0])
		}
	})
}
