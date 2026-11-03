package lickren

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func containerdConfig(c *Config) string {
	root := filepath.Join(c.ContainerdDir(), "root")
	state := filepath.Join(c.ContainerdDir(), "state")
	opt := filepath.Join(c.ContainerdDir(), "opt")
	return fmt.Sprintf(`version = 3
root = %q
state = %q
[grpc]
  address = %q
  uid = %d
  gid = %d
[plugins.'io.containerd.snapshotter.v1.erofs']
  default_size = '64M'
[plugins.'io.containerd.differ.v1.erofs']
  mkfs_options = ['-b4096']
[plugins.'io.containerd.transfer.v1.local']
  [[plugins.'io.containerd.transfer.v1.local'.unpack_config]]
    platform = 'linux/arm64'
    snapshotter = 'erofs'
    differ = 'erofs'
[plugins.'io.containerd.internal.v1.opt']
  path = %q
`, root, state, c.ContainerdSock, os.Getuid(), os.Getgid(), opt)
}

func (c *Config) EnsureContainerd(ctx context.Context) error {
	if c.ExternalContainer {
		return c.waitContainerd(ctx, 3*time.Second)
	}
	if _, err := os.Stat(c.ContainerdSock); err == nil {
		if c.ctrVersion(ctx) == nil {
			return nil
		}
	}
	if err := os.MkdirAll(c.ContainerdDir(), 0o700); err != nil {
		return err
	}
	// A stale socket from an unclean shutdown prevents bind. It is safe to
	// remove only after the readiness probe above failed.
	if _, err := os.Stat(c.ContainerdSock); err == nil {
		_ = os.Remove(c.ContainerdSock)
	}
	for _, sub := range []string{"root", "state", "opt"} {
		if err := os.MkdirAll(filepath.Join(c.ContainerdDir(), sub), 0o700); err != nil {
			return err
		}
	}
	if err := os.WriteFile(c.ContainerdConfigPath(), []byte(containerdConfig(c)), 0o600); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(c.ContainerdDir(), "containerd.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "containerd", "--config", c.ContainerdConfigPath()) // #nosec G204 -- local containerd path is derived from trusted config
	cmd.Env = c.Env()
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return fmt.Errorf("start containerd: %w", err)
	}
	_ = cmd.Process.Release()
	_ = logFile.Close()
	if err := c.waitContainerd(ctx, 20*time.Second); err != nil {
		return fmt.Errorf("%w; see %s", err, filepath.Join(c.ContainerdDir(), "containerd.log"))
	}
	return nil
}

func (c *Config) waitContainerd(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := c.ctrVersion(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return fmt.Errorf("containerd did not become ready at %s", c.ContainerdSock)
}

func (c *Config) ctrVersion(ctx context.Context) error {
	_, err := c.ctr(ctx, "version")
	return err
}

func (c *Config) ctr(ctx context.Context, args ...string) (string, error) {
	full := append([]string{"--address", c.ContainerdSock, "--namespace", c.Namespace}, args...)
	cmd := exec.CommandContext(ctx, c.CTR, full...) // #nosec G204 -- CTR is an operator-configured local binary
	cmd.Env = c.Env()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w: %s", c.CTR, strings.Join(full, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func (c *Config) EnsureImage(ctx context.Context) error {
	out, err := c.ctr(ctx, "images", "ls", "-q")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == c.Image {
			return nil
		}
	}
	if _, err := c.ctr(ctx, "images", "pull", "--platform", "linux/arm64", "--snapshotter", c.Snapshotter, c.Image); err != nil {
		return fmt.Errorf("pull %s: %w", c.Image, err)
	}
	return nil
}

func (c *Config) ContainerExists(ctx context.Context, containerID string) bool {
	out, err := c.ctr(ctx, "containers", "ls", "-q")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == containerID {
			return true
		}
	}
	return false
}

func (c *Config) TaskRunning(ctx context.Context, containerID string) bool {
	out, err := c.ctr(ctx, "tasks", "ls", "-q")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == containerID {
			return true
		}
	}
	return false
}
