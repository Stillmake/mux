package ui

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	monitorOutput uint32 = 1 << iota
	monitorState
)

var (
	prefixOutput         = []byte("%output ")
	prefixExtendedOutput = []byte("%extended-output ")
	prefixBegin          = []byte("%begin ")
	prefixEnd            = []byte("%end ")
	prefixError          = []byte("%error ")
)

// controlMonitor watches the selected session without changing its dimensions.
// Notifications are coalesced until the UI's next refresh tick.
type controlMonitor struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
	target string
	seq    atomic.Uint64
	events atomic.Uint32
	pid    atomic.Int64
}

// nextSeq advances the desired-target generation so older async switches are ignored.
func (m *controlMonitor) nextSeq() uint64 {
	return m.seq.Add(1)
}

// selectSessionAsync switches the monitored session only if seq is still the latest request.
func (m *controlMonitor) selectSessionAsync(target string, seq uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seq.Load() != seq {
		return
	}
	m.selectSessionLocked(target)
}

// close cancels any pending async switches and waits for the control client to exit.
func (m *controlMonitor) close() {
	m.seq.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.selectSessionLocked("")
}

func (m *controlMonitor) selectSessionLocked(target string) {
	if target == m.target {
		return
	}
	if m.cancel != nil {
		m.cancel()
		<-m.done
	}
	m.target = target
	m.cancel = nil
	if target == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.done = make(chan struct{})
	go func() {
		defer close(m.done)
		for ctx.Err() == nil {
			args := []string{"-C", "attach-session", "-f", "ignore-size", "-t", "=" + target}
			if socket, _, ok := strings.Cut(os.Getenv("TMUX"), ","); ok && socket != "" {
				args = append([]string{"-S", socket}, args...)
			}
			cmd := exec.CommandContext(ctx, "tmux", args...)
			for _, env := range os.Environ() {
				if !strings.HasPrefix(env, "TMUX=") {
					cmd.Env = append(cmd.Env, env)
				}
			}
			stdout, err := cmd.StdoutPipe()
			stdin, stdinErr := cmd.StdinPipe()
			if err == nil && stdinErr == nil {
				err = cmd.Start()
			} else {
				if stdout != nil {
					stdout.Close()
				}
				if stdin != nil {
					stdin.Close()
				}
				if err == nil {
					err = stdinErr
				}
			}
			if err == nil {
				m.pid.Store(int64(cmd.Process.Pid))
				m.events.Or(monitorState | monitorOutput)
				scanner := bufio.NewScanner(stdout)
				scanner.Buffer(make([]byte, 4096), 4*1024*1024)
				for scanner.Scan() {
					line := scanner.Bytes()
					if bytes.HasPrefix(line, prefixOutput) || bytes.HasPrefix(line, prefixExtendedOutput) {
						m.events.Or(monitorOutput)
					} else if len(line) > 0 && line[0] == '%' &&
						!bytes.HasPrefix(line, prefixBegin) &&
						!bytes.HasPrefix(line, prefixEnd) &&
						!bytes.HasPrefix(line, prefixError) {
						m.events.Or(monitorState | monitorOutput)
					}
				}
				if scanner.Err() != nil {
					cmd.Process.Kill()
				}
				stdin.Close()
				cmd.Wait()
				m.pid.Store(0)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}()
}
