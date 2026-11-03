package lickren

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func LoadState(c *Config) (*State, error) {
	data, err := os.ReadFile(c.StatePath())
	if errors.Is(err, os.ErrNotExist) {
		return &State{Version: StateVersion, Sandboxes: map[string]*Sandbox{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	if st.Sandboxes == nil {
		st.Sandboxes = map[string]*Sandbox{}
	}
	if st.Version != StateVersion {
		return nil, errors.New("unsupported state version")
	}
	return &st, nil
}

func SaveState(c *Config, st *State) error {
	if st.Sandboxes == nil {
		st.Sandboxes = map[string]*Sandbox{}
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.StatePath() + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.StatePath())
}

type lockedState struct {
	file *os.File
	st   *State
	c    *Config
}

func LockState(c *Config) (*lockedState, error) {
	if err := os.MkdirAll(c.Home, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(c.LockPath(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	st, err := LoadState(c)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &lockedState{file: f, st: st, c: c}, nil
}

func (l *lockedState) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	return l.file.Close()
}

func (l *lockedState) Save() error { return SaveState(l.c, l.st) }

func (c *Config) SandboxRoot(name string) string {
	return filepath.Join(c.Home, "sandboxes", name)
}
