package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type savedState struct {
	Sort        string `json:"sort"`
	ListPercent int    `json:"list_percent"`
}

func statePath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "mux", "state.stillmake.json"), nil
}

func (m *Model) saveState() {
	path, err := statePath()
	if err == nil {
		var data []byte
		data, err = json.Marshal(savedState{
			Sort:        [...]string{"name", "activity", "created_asc", "created_desc"}[m.sortMode],
			ListPercent: m.listPercent,
		})
		if err == nil {
			err = os.MkdirAll(filepath.Dir(path), 0700)
		}
		if err == nil {
			var file *os.File
			file, err = os.CreateTemp(filepath.Dir(path), ".state-*")
			if err == nil {
				defer os.Remove(file.Name())
				_, err = file.Write(append(data, '\n'))
				if closeErr := file.Close(); err == nil {
					err = closeErr
				}
				if err == nil {
					err = os.Rename(file.Name(), path)
				}
			}
		}
	}
	if err != nil {
		m.stateErr = fmt.Errorf("save state: %w", err)
	} else {
		m.stateErr = nil
	}
}
