package rheic

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

type Config struct {
	Home              string
	RunDir            string
	Containerd        string
	ContainerdSock    string
	Runtime           string
	Snapshotter       string
	Image             string
	CTR               string
	GVProxy           string
	NerdboxDir        string
	LibkrunPath       string
	Namespace         string
	DNSUpstream       string
	ExternalContainer bool
}

func DefaultConfig() (*Config, error) {
	home := os.Getenv("RHEIC_HOME")
	if home == "" {
		u, err := user.Current()
		if err != nil {
			return nil, err
		}
		home = filepath.Join(u.HomeDir, ".rheic")
	}
	home, err := filepath.Abs(home)
	if err != nil {
		return nil, err
	}
	uid := os.Getuid()
	runDir := os.Getenv("RHEIC_RUN_DIR")
	if runDir == "" {
		if os.Getenv("XDG_RUNTIME_DIR") != "" {
			runDir = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "rheic")
		} else {
			runDir = filepath.Join(os.TempDir(), fmt.Sprintf("rheic-%d", uid))
		}
	}
	runDir, err = filepath.Abs(runDir)
	if err != nil {
		return nil, err
	}
	c := &Config{
		Home:        home,
		RunDir:      runDir,
		Runtime:     envOr("RHEIC_RUNTIME", "io.containerd.nerdbox.v1"),
		Snapshotter: envOr("RHEIC_SNAPSHOTTER", "erofs"),
		Image:       envOr("RHEIC_IMAGE", DefaultImage),
		CTR:         envOr("RHEIC_CTR", "ctr"),
		GVProxy:     envOr("RHEIC_GVPROXY", "gvproxy-policy-v2"),
		NerdboxDir:  os.Getenv("RHEIC_NERDBOX_DIR"),
		LibkrunPath: os.Getenv("RHEIC_LIBKRUN_PATH"),
		Namespace:   envOr("RHEIC_NAMESPACE", "rheic"),
		DNSUpstream: os.Getenv("RHEIC_DNS_UPSTREAM"),
	}
	c.Containerd = filepath.Join(home, "containerd", "containerd.sock")
	c.ContainerdSock = c.Containerd
	if external := os.Getenv("RHEIC_CONTAINERD"); external != "" {
		c.Containerd = external
		c.ContainerdSock = external
		c.ExternalContainer = true
	}
	return c, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c *Config) StatePath() string     { return filepath.Join(c.Home, "state.json") }
func (c *Config) LockPath() string      { return filepath.Join(c.Home, "state.lock") }
func (c *Config) ContainerdDir() string { return filepath.Join(c.Home, "containerd") }
func (c *Config) ContainerdConfigPath() string {
	return filepath.Join(c.ContainerdDir(), "config.toml")
}
func (c *Config) SandboxDir(name string) string { return filepath.Join(c.Home, "sandboxes", name) }
func (c *Config) AuditPath(name string) string {
	return filepath.Join(c.SandboxDir(name), "egress.jsonl")
}
func (c *Config) ExchangeDir(name string) string {
	return filepath.Join(c.SandboxDir(name), "exchange")
}
func (c *Config) GatewayConfigPath(name string) string {
	return filepath.Join(c.RunDir, name+".yaml")
}
func (c *Config) GatewaySocketPath(name string) string {
	return filepath.Join(c.RunDir, name+".sock")
}
func (c *Config) GatewayLogPath(name string) string {
	return filepath.Join(c.RunDir, name+".gateway.log")
}
func (c *Config) FifoDir(name string) string {
	return filepath.Join(c.RunDir, name+"-fifo")
}

func (c *Config) EnsureDirs() error {
	for _, dir := range []string{c.Home, c.RunDir, filepath.Join(c.Home, "sandboxes"), filepath.Join(c.Home, "containerd")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) Env() []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "PATH=") || strings.HasPrefix(entry, "LIBKRUN_PATH=") {
			continue
		}
		env = append(env, entry)
	}
	pathParts := []string{os.Getenv("PATH")}
	for _, dir := range []string{c.NerdboxDir, "/opt/homebrew/opt/e2fsprogs/sbin", "/usr/local/opt/e2fsprogs/sbin", "/usr/sbin", "/sbin"} {
		if dir != "" {
			pathParts = append(pathParts, dir)
		}
	}
	env = append(env, "PATH="+strings.Join(pathParts, string(os.PathListSeparator)))
	libParts := []string{c.LibkrunPath, "/opt/homebrew/opt/libkrun/lib", c.NerdboxDir}
	nonEmpty := false
	for _, p := range libParts {
		if p != "" {
			nonEmpty = true
			break
		}
	}
	if nonEmpty {
		var kept []string
		for _, p := range libParts {
			if p != "" {
				kept = append(kept, p)
			}
		}
		env = append(env, "LIBKRUN_PATH="+strings.Join(kept, string(os.PathListSeparator)))
	}
	return env
}
