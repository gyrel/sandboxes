package lickren

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var nameRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,46}[a-z0-9])?$`)

var execSeq uint64

func ValidateName(name string) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("invalid sandbox name %q: use 1-48 lowercase letters, digits, or '-'", name)
	}
	return nil
}

type CreateOptions struct {
	Name       string
	Agent      string
	Image      string
	Workspaces []string
	Env        []string
	Allow      []Rule
	Ports      []Port
	CPU        uint8
	MemoryMiB  uint32
	Privileged bool
}

func containerID(name string) string { return "lickren-" + name }

func guestIP() string { return "192.168.127.3" }

func parseWorkspace(spec string) (Mount, error) {
	ro := false
	if strings.HasSuffix(spec, ":ro") {
		ro = true
		spec = strings.TrimSuffix(spec, ":ro")
	}
	if strings.ContainsAny(spec, ",\x00") {
		return Mount{}, fmt.Errorf("workspace path contains an unsupported character: %q", spec)
	}
	abs, err := filepath.Abs(spec)
	if err != nil {
		return Mount{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Mount{}, fmt.Errorf("workspace %s: %w", abs, err)
	}
	if !info.IsDir() {
		return Mount{}, fmt.Errorf("workspace %s is not a directory", abs)
	}
	return Mount{Host: abs, RO: ro}, nil
}

func (a *App) Create(ctx context.Context, opts CreateOptions) (*Sandbox, error) {
	if err := ValidateName(opts.Name); err != nil {
		return nil, err
	}
	if opts.Image == "" {
		opts.Image = a.Config.Image
	}
	if opts.CPU == 0 {
		opts.CPU = 2
	}
	if opts.MemoryMiB == 0 {
		opts.MemoryMiB = 1024
	}
	if len(opts.Workspaces) > 0 {
		// Reject duplicate destinations; they would make the OCI spec ambiguous.
		seen := map[string]bool{}
		for i := range opts.Workspaces {
			m, err := parseWorkspace(opts.Workspaces[i])
			if err != nil {
				return nil, err
			}
			if seen[m.Host] {
				return nil, fmt.Errorf("duplicate workspace %s", m.Host)
			}
			seen[m.Host] = true
			opts.Workspaces[i] = m.Host
			if m.RO {
				opts.Workspaces[i] += ":ro"
			}
		}
	}
	for _, e := range opts.Env {
		if !strings.Contains(e, "=") || strings.HasPrefix(e, "=") {
			return nil, fmt.Errorf("invalid environment entry %q; expected KEY=VALUE", e)
		}
	}
	if err := a.Config.EnsureContainerd(ctx); err != nil {
		return nil, err
	}
	if err := a.Config.EnsureImage(ctx); err != nil {
		return nil, err
	}

	ls, err := LockState(a.Config)
	if err != nil {
		return nil, err
	}
	defer func() { _ = ls.Close() }()
	if _, ok := ls.st.Sandboxes[opts.Name]; ok {
		return nil, fmt.Errorf("sandbox %q already exists", opts.Name)
	}

	sb := &Sandbox{
		Name:          opts.Name,
		Agent:         opts.Agent,
		Image:         opts.Image,
		ContainerID:   containerID(opts.Name),
		Status:        "creating",
		Created:       time.Now().UTC(),
		CPU:           opts.CPU,
		MemoryMiB:     opts.MemoryMiB,
		Env:           append([]string(nil), opts.Env...),
		MAC:           gatewayMAC(opts.Name),
		GatewaySocket: a.Config.GatewaySocketPath(opts.Name),
		CreatedBy:     os.Getenv("USER"),
	}
	sb.Policy = Policy{Revision: 1, Allow: append([]Rule(nil), opts.Allow...)}
	sb.Ports = append([]Port(nil), opts.Ports...)
	if len(opts.Workspaces) > 0 {
		primary, err := parseWorkspace(opts.Workspaces[0])
		if err != nil {
			return nil, err
		}
		sb.Workspace = primary.Host
		for _, spec := range opts.Workspaces[1:] {
			m, err := parseWorkspace(spec)
			if err != nil {
				return nil, err
			}
			sb.ExtraMounts = append(sb.ExtraMounts, m)
		}
	}
	// The first workspace is always read-write; extra workspaces may be RO.
	primaryMount := Mount{Host: sb.Workspace, RO: false}
	if sb.Workspace == "" {
		primaryMount = Mount{}
	}

	// The state has no record for this name, so an existing containerd
	// container is an orphan from an interrupted create.
	if a.Config.ContainerExists(ctx, sb.ContainerID) {
		_, _ = a.Config.ctr(ctx, "tasks", "delete", "-f", sb.ContainerID)
		_, _ = a.Config.ctr(ctx, "containers", "delete", sb.ContainerID)
	}

	if err := os.MkdirAll(a.Config.SandboxDir(sb.Name), 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(a.Config.ExchangeDir(sb.Name), 0o700); err != nil {
		return nil, err
	}
	if entries, err := os.ReadDir(a.Config.ExchangeDir(sb.Name)); err == nil {
		for _, e := range entries {
			_ = os.RemoveAll(filepath.Join(a.Config.ExchangeDir(sb.Name), e.Name()))
		}
	}
	if err := os.MkdirAll(a.Config.FifoDir(sb.Name), 0o700); err != nil {
		return nil, err
	}
	if err := a.Config.StartGateway(ctx, sb); err != nil {
		a.Config.StopGateway(sb)
		return nil, err
	}

	args := []string{
		"run", "--detach",
		"--fifo-dir", a.Config.FifoDir(sb.Name),
		"--snapshotter", a.Config.Snapshotter,
		"--runtime", a.Config.Runtime,
		"--label", "io.lickren.sandbox=" + sb.Name,
		"--annotation", fmt.Sprintf("io.containerd.nerdbox.network.0=socket=%s,mode=unixgram,mac=%s,addr=192.168.127.2/24", sb.GatewaySocket, sb.MAC),
		"--annotation", fmt.Sprintf("io.containerd.nerdbox.ctr.network.0=vmmac=%s,addr=%s/24,gw=192.168.127.1", sb.MAC, guestIP()),
		"--cpus", strconv.Itoa(int(sb.CPU)),
		"--memory-limit", strconv.FormatUint(uint64(sb.MemoryMiB)*1024*1024, 10),
	}
	if primaryMount.Host != "" {
		args = append(args, "--mount", mountSpec(primaryMount))
	}
	for _, m := range sb.ExtraMounts {
		args = append(args, "--mount", mountSpec(m))
	}
	args = append(args, "--mount", mountSpecAt(a.Config.ExchangeDir(sb.Name), guestExchange, false))
	if sb.Privileged {
		args = append(args,
			"--privileged",
			"--cap-add", "SYS_ADMIN",
			"--cap-add", "NET_ADMIN",
			"--annotation", "io.lickren.privileged=true",
		)
	}
	for _, e := range sb.Env {
		args = append(args, "--env", e)
	}
	args = append(args, sb.Image, sb.ContainerID, "/bin/sh", "-c", "trap 'exit 0' TERM INT; while :; do sleep 3600; done")
	if out, err := a.Config.ctr(ctx, args...); err != nil {
		a.Config.StopGateway(sb)
		return nil, fmt.Errorf("create container: %w: %s", err, out)
	}
	if err := a.waitRunning(ctx, sb, 30*time.Second); err != nil {
		_ = a.forceDelete(ctx, sb)
		a.Config.StopGateway(sb)
		return nil, err
	}
	sb.Status = "running"
	ls.st.Sandboxes[sb.Name] = sb
	if err := ls.Save(); err != nil {
		return nil, err
	}
	return sb, nil
}

func mountSpec(m Mount) string {
	return mountSpecAt(m.Host, m.Host, m.RO)
}

func mountSpecAt(src, dst string, ro bool) string {
	opts := "rbind:rw"
	if ro {
		opts = "rbind:ro"
	}
	return fmt.Sprintf("type=bind,src=%s,dst=%s,options=%s", src, dst, opts)
}

func (a *App) waitRunning(ctx context.Context, sb *Sandbox, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if a.Config.TaskRunning(ctx, sb.ContainerID) {
			// The task exists; verify the guest agent is reachable.
			if code, err := a.execRaw(ctx, sb, []string{"/bin/true"}, "/", nil, false, ""); err == nil && code == 0 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return fmt.Errorf("sandbox %s did not become ready; see %s", sb.Name, a.Config.GatewayLogPath(sb.Name))
}

func (a *App) Start(ctx context.Context, name string) error {
	ls, err := LockState(a.Config)
	if err != nil {
		return err
	}
	defer func() { _ = ls.Close() }()
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		return fmt.Errorf("sandbox %q not found", name)
	}
	if a.Config.TaskRunning(ctx, sb.ContainerID) {
		if sb.GatewayPID > 0 && pidAlive(sb.GatewayPID) {
			sb.Status = "running"
			return ls.Save()
		}
		// The VM survived but its gateway did not. Restart the gateway so the
		// NIC has a policy path again; do not report a running sandbox without it.
		a.Config.StopGateway(sb)
		if err := a.Config.StartGateway(ctx, sb); err != nil {
			return err
		}
		sb.Status = "running"
		return ls.Save()
	}
	if !a.Config.TaskRunning(ctx, sb.ContainerID) {
		// A stopped task is deleted before a fresh VM is started.
		_, _ = a.Config.ctr(ctx, "tasks", "delete", "-f", sb.ContainerID)
		a.Config.StopGateway(sb)
		if err := a.Config.StartGateway(ctx, sb); err != nil {
			return err
		}
		if _, err := a.Config.ctr(ctx, "tasks", "start", "-d", "--fifo-dir", a.Config.FifoDir(sb.Name), sb.ContainerID); err != nil {
			a.Config.StopGateway(sb)
			return fmt.Errorf("start task: %w", err)
		}
		if err := a.waitRunning(ctx, sb, 30*time.Second); err != nil {
			a.Config.StopGateway(sb)
			return err
		}
	}
	sb.Status = "running"
	return ls.Save()
}

func (a *App) Stop(ctx context.Context, name string) error {
	ls, err := LockState(a.Config)
	if err != nil {
		return err
	}
	defer func() { _ = ls.Close() }()
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		return fmt.Errorf("sandbox %q not found", name)
	}
	if a.Config.TaskRunning(ctx, sb.ContainerID) {
		_, _ = a.Config.ctr(ctx, "tasks", "kill", "-s", "SIGTERM", sb.ContainerID)
		for i := 0; i < 50; i++ {
			if !a.Config.TaskRunning(ctx, sb.ContainerID) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if a.Config.TaskRunning(ctx, sb.ContainerID) {
			_, _ = a.Config.ctr(ctx, "tasks", "kill", "-s", "SIGKILL", sb.ContainerID)
		}
		_, _ = a.Config.ctr(ctx, "tasks", "delete", "-f", sb.ContainerID)
	}
	a.Config.StopGateway(sb)
	sb.Status = "stopped"
	return ls.Save()
}

func (a *App) Remove(ctx context.Context, names []string, force bool) error {
	ls, err := LockState(a.Config)
	if err != nil {
		return err
	}
	defer func() { _ = ls.Close() }()
	for _, name := range names {
		sb, ok := ls.st.Sandboxes[name]
		if !ok {
			return fmt.Errorf("sandbox %q not found", name)
		}
		_ = a.stopLocked(ctx, sb)
		if _, err := a.Config.ctr(ctx, "containers", "delete", sb.ContainerID); err != nil {
			if !force {
				return fmt.Errorf("delete container %s: %w", sb.ContainerID, err)
			}
		}
		a.Config.StopGateway(sb)
		_ = os.RemoveAll(a.Config.SandboxDir(name))
		delete(ls.st.Sandboxes, name)
	}
	return ls.Save()
}

func (a *App) stopLocked(ctx context.Context, sb *Sandbox) error {
	if a.Config.TaskRunning(ctx, sb.ContainerID) {
		_, _ = a.Config.ctr(ctx, "tasks", "kill", "-s", "SIGKILL", sb.ContainerID)
		_, _ = a.Config.ctr(ctx, "tasks", "delete", "-f", sb.ContainerID)
	}
	a.Config.StopGateway(sb)
	return nil
}

func (a *App) forceDelete(ctx context.Context, sb *Sandbox) error {
	_, _ = a.Config.ctr(ctx, "tasks", "delete", "-f", sb.ContainerID)
	_, err := a.Config.ctr(ctx, "containers", "delete", sb.ContainerID)
	return err
}

func (a *App) Exec(ctx context.Context, name string, argv []string, cwd string, env []string, tty bool, user string) (int, error) {
	if len(argv) == 0 {
		return 1, errors.New("no command specified")
	}
	ls, err := LockState(a.Config)
	if err != nil {
		return 1, err
	}
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		_ = ls.Close()
		return 1, fmt.Errorf("sandbox %q not found", name)
	}
	running := a.Config.TaskRunning(ctx, sb.ContainerID)
	_ = ls.Close()
	if !running {
		if err := a.Start(ctx, name); err != nil {
			return 1, err
		}
	}
	if cwd == "" {
		if sb.Workspace != "" {
			cwd = sb.Workspace
		} else {
			cwd = "/"
		}
	}
	return a.execRaw(ctx, sb, argv, cwd, env, tty, user)
}

func (a *App) execRaw(ctx context.Context, sb *Sandbox, argv []string, cwd string, env []string, tty bool, user string) (int, error) {
	id := fmt.Sprintf("lickren-exec-%d-%s", atomic.AddUint64(&execSeq, 1), randomHex(4))
	args := []string{"tasks", "exec", "--fifo-dir", a.Config.FifoDir(sb.Name), "--exec-id", id, "--cwd", cwd}
	if tty {
		args = append(args, "--tty")
	}
	if user != "" {
		args = append(args, "--user", user)
	}
	args = append(args, sb.ContainerID)
	if len(env) > 0 {
		args = append(args, "/usr/bin/env")
		args = append(args, env...)
	}
	args = append(args, argv...)
	cmd := exec.CommandContext(ctx, a.Config.CTR, append([]string{"--address", a.Config.ContainerdSock, "--namespace", a.Config.Namespace}, args...)...) // #nosec G204 -- CTR and args are operator-controlled local execution
	cmd.Env = a.Config.Env()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 1, err
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *App) List(ctx context.Context) ([]*Sandbox, error) {
	ls, err := LockState(a.Config)
	if err != nil {
		return nil, err
	}
	defer func() { _ = ls.Close() }()
	out := make([]*Sandbox, 0, len(ls.st.Sandboxes))
	for _, sb := range ls.st.Sandboxes {
		if a.Config.TaskRunning(ctx, sb.ContainerID) {
			sb.Status = "running"
		} else if sb.Status == "running" {
			sb.Status = "stopped"
		}
		out = append(out, sb)
	}
	return out, nil
}

func (a *App) Get(name string) (*Sandbox, error) {
	ls, err := LockState(a.Config)
	if err != nil {
		return nil, err
	}
	defer func() { _ = ls.Close() }()
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		return nil, fmt.Errorf("sandbox %q not found", name)
	}
	return sb, nil
}
