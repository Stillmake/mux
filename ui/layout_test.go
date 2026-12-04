package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Stillmake/mux/tmux"
)

func TestLayoutDimensions(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "claude", WindowCount: 1, Created: time.Now().Add(-2 * time.Hour), Attached: true, Directory: "/Users/test/workspace/project1"},
		{Name: "dev-server", WindowCount: 2, Created: time.Now().Add(-24 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project2"},
		{Name: "deploy", WindowCount: 1, Created: time.Now().Add(-48 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project3"},
	}

	widths := []int{80, 120, 160, 200}
	heights := []int{20, 30, 40, 50}

	for _, w := range widths {
		for _, h := range heights {
			t.Run("", func(t *testing.T) {
				m := NewModel()
				m.width = w
				m.height = h
				m.sessions = sessions
				m.filtered = sessions
				m.cursor = 0

				output := m.viewMain()
				lines := strings.Split(output, "\n")

				t.Logf("w=%d h=%d => output lines=%d", w, h, len(lines))

				if len(lines) > h {
					t.Errorf("w=%d h=%d: output has %d lines, exceeds terminal height %d", w, h, len(lines), h)
					// Print first and last few lines for debugging
					for i, l := range lines {
						if i < 3 || i >= len(lines)-3 {
							t.Logf("  line %d (len=%d): %q", i, len(l), truncStr(l, 80))
						}
					}
				}
			})
		}
	}
}

func TestListPreviewSameHeight(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "claude", WindowCount: 1, Created: time.Now(), Attached: true, Directory: "/Users/test/project"},
		{Name: "dev", WindowCount: 1, Created: time.Now(), Attached: false, Directory: "/Users/test/dev"},
	}

	width := 120
	height := 30

	listWidth := width * 2 / 5
	previewWidth := width - listWidth
	contentHeight := height - 3

	listOut := renderSessionList(sessions, 0, "", listWidth, contentHeight)
	previewOut := renderPreview(&sessions[0], "", previewWidth, contentHeight, nil, false, 0)

	listLines := strings.Count(listOut, "\n") + 1
	previewLines := strings.Count(previewOut, "\n") + 1

	t.Logf("list lines=%d, preview lines=%d, contentHeight=%d", listLines, previewLines, contentHeight)

	if listLines != previewLines {
		t.Errorf("height mismatch: list=%d preview=%d", listLines, previewLines)
	}
}

func TestSessionListScrolling(t *testing.T) {
	// Create more sessions than can fit in a small viewport
	sessions := make([]tmux.Session, 20)
	for i := range sessions {
		sessions[i] = tmux.Session{
			Name:        fmt.Sprintf("session-%02d", i),
			WindowCount: 1,
			Created:     time.Now(),
		}
	}

	width := 60
	height := 10 // innerHeight = 8, so only 8 sessions visible

	// Cursor at 0: first session should be visible
	out := renderSessionList(sessions, 0, "", width, height)
	if !strings.Contains(out, "session-00") {
		t.Error("cursor=0: expected session-00 to be visible")
	}

	// Cursor at 15: should scroll so session-15 is visible
	out = renderSessionList(sessions, 15, "", width, height)
	if !strings.Contains(out, "session-15") {
		t.Error("cursor=15: expected session-15 to be visible")
	}
	// session-00 should be scrolled out
	if strings.Contains(out, "session-00") {
		t.Error("cursor=15: expected session-00 to be scrolled out")
	}

	// Cursor at last session
	out = renderSessionList(sessions, 19, "", width, height)
	if !strings.Contains(out, "session-19") {
		t.Error("cursor=19: expected session-19 to be visible")
	}
}

func TestSessionRowTwoLines(t *testing.T) {
	sessions := []tmux.Session{
		{
			Name:      "work",
			Created:   time.Now(),
			Attached:  true,
			Directory: "/tmp/my-project",
			GitBranch: "feat/two-line",
		},
	}

	out := renderSessionList(sessions, 0, "", 60, 6)
	lines := strings.Split(out, "\n")
	// lines[0] is top border, lines[1] is session name row, lines[2] is dir + branch row
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "work") {
		t.Errorf("line 1 should contain session name 'work', got %q", lines[1])
	}
	if strings.Contains(lines[1], "feat/two-line") {
		t.Errorf("line 1 should not contain git branch, got %q", lines[1])
	}
	if !strings.Contains(lines[2], "/tmp/my-project") || !strings.Contains(lines[2], "feat/two-line") {
		t.Errorf("line 2 should contain directory and git branch, got %q", lines[2])
	}

	sessions[0].PaneDead = true
	deadOut := renderSessionList(sessions, 0, "", 60, 6)
	deadLines := strings.Split(deadOut, "\n")
	if !strings.Contains(deadLines[2], "[dead]") {
		t.Errorf("line 2 should contain [dead] when PaneDead is true, got %q", deadLines[2])
	}
}

func TestApplyFilter_PreservesSelectionAcrossReorder(t *testing.T) {
	m := NewModel()
	m.sessions = []tmux.Session{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	m.applyFilter()
	m.cursor = 2
	m.selectedSession = "c"

	m.sessions = []tmux.Session{{Name: "b"}, {Name: "c"}, {Name: "a"}}
	m.applyFilter()

	if m.cursor != 1 {
		t.Fatalf("cursor = %d, want 1 (following session 'c')", m.cursor)
	}
	if got := m.currentSessionName(); got != "c" {
		t.Errorf("currentSessionName() = %q, want %q", got, "c")
	}
}

func TestMergeSessionOrder(t *testing.T) {
	existing := []tmux.Session{
		{Name: "a", Directory: "/old-a"},
		{Name: "b", Directory: "/old-b"},
		{Name: "c", Directory: "/old-c"},
	}
	// Simulate "c" jumping to top in incoming due to control-mode attach bumping activity,
	// "b" removed, and "d" newly created.
	incoming := []tmux.Session{
		{Name: "c", Directory: "/new-c"},
		{Name: "d", Directory: "/new-d"},
		{Name: "a", Directory: "/new-a"},
	}

	got := mergeSessionOrder(existing, incoming)
	wantNames := []string{"d", "a", "c"}
	if len(got) != len(wantNames) {
		t.Fatalf("len = %d, want %d: %+v", len(got), len(wantNames), got)
	}
	for i, want := range wantNames {
		if got[i].Name != want {
			t.Errorf("got[%d].Name = %q, want %q", i, got[i].Name, want)
		}
	}
	if got[2].Directory != "/new-c" {
		t.Errorf("expected metadata to update in place, got Directory=%q", got[2].Directory)
	}
}

func TestSortSessions(t *testing.T) {
	base := time.Unix(1700000000, 0)
	makeSessions := func() []tmux.Session {
		return []tmux.Session{
			{Name: "mid", Created: base.Add(10 * time.Minute), Activity: base.Add(30 * time.Minute), Attached: false},
			{Name: "old", Created: base, Activity: base.Add(10 * time.Minute), Attached: true},
			{Name: "new", Created: base.Add(20 * time.Minute), Activity: base.Add(20 * time.Minute), Attached: false},
		}
	}

	s := makeSessions()
	sortSessions(s, sortAlpha)
	if got := []string{s[0].Name, s[1].Name, s[2].Name}; strings.Join(got, ",") != "mid,new,old" {
		t.Errorf("sortAlpha = %v, want [mid new old]", got)
	}

	s = makeSessions()
	sortSessions(s, sortActivity)
	if got := []string{s[0].Name, s[1].Name, s[2].Name}; strings.Join(got, ",") != "old,mid,new" {
		t.Errorf("sortActivity = %v, want [old mid new]", got)
	}

	s = makeSessions()
	sortSessions(s, sortCreatedAsc)
	if got := []string{s[0].Name, s[1].Name, s[2].Name}; strings.Join(got, ",") != "old,mid,new" {
		t.Errorf("sortCreatedAsc = %v, want [old mid new]", got)
	}

	s = makeSessions()
	sortSessions(s, sortCreatedDesc)
	if got := []string{s[0].Name, s[1].Name, s[2].Name}; strings.Join(got, ",") != "new,mid,old" {
		t.Errorf("sortCreatedDesc = %v, want [new mid old]", got)
	}
}

func truncStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
