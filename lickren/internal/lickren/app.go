package lickren

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const Version = "0.1.0"

type App struct {
	Config *Config
}

func New() (*App, error) {
	c, err := DefaultConfig()
	if err != nil {
		return nil, err
	}
	if err := c.EnsureDirs(); err != nil {
		return nil, err
	}
	return &App{Config: c}, nil
}

func ParseRule(spec string) (Rule, error) {
	proto := "tcp"
	if strings.HasPrefix(spec, "udp:") {
		proto = "udp"
		spec = strings.TrimPrefix(spec, "udp:")
	}
	cidr := spec
	port := uint16(0)
	if i := strings.LastIndex(spec, ":"); i > 0 && !strings.Contains(spec[i+1:], "/") {
		p, err := strconv.ParseUint(spec[i+1:], 10, 16)
		if err == nil {
			port = uint16(p)
			cidr = spec[:i]
		}
	}
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return Rule{}, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
	}
	if ip.To4() == nil {
		return Rule{}, fmt.Errorf("IPv6 is not supported by this gateway: %s", cidr)
	}
	_ = network
	return Rule{Protocol: proto, CIDR: cidr, Port: port}, nil
}

func ParsePublish(spec string) (Port, error) {
	parts := strings.Split(spec, ":")
	if len(parts) != 2 {
		return Port{}, fmt.Errorf("publish must be HOST_PORT:GUEST_PORT, got %q", spec)
	}
	host, err := strconv.ParseUint(parts[0], 10, 16)
	if err != nil || host == 0 {
		return Port{}, fmt.Errorf("invalid host port %q", parts[0])
	}
	guest, err := strconv.ParseUint(parts[1], 10, 16)
	if err != nil || guest == 0 {
		return Port{}, fmt.Errorf("invalid guest port %q", parts[1])
	}
	return Port{Host: uint16(host), Guest: uint16(guest), Proto: "tcp"}, nil
}

func (a *App) Allow(ctx context.Context, name, spec string, deny bool) error {
	rule, err := ParseRule(spec)
	if err != nil {
		return err
	}
	ls, err := LockState(a.Config)
	if err != nil {
		return err
	}
	defer func() { _ = ls.Close() }()
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		return fmt.Errorf("sandbox %q not found", name)
	}
	sb.Policy.Revision++
	if deny {
		sb.Policy.Deny = append(sb.Policy.Deny, rule)
	} else {
		sb.Policy.Allow = append(sb.Policy.Allow, rule)
	}
	if err := ls.Save(); err != nil {
		return err
	}
	if sb.GatewayPID > 0 && pidAlive(sb.GatewayPID) {
		if err := a.Config.ReloadPolicy(sb); err != nil {
			return fmt.Errorf("policy saved but gateway reload failed: %w", err)
		}
	}
	return nil
}

func (a *App) ClearPolicy(ctx context.Context, name string) error {
	ls, err := LockState(a.Config)
	if err != nil {
		return err
	}
	defer func() { _ = ls.Close() }()
	sb, ok := ls.st.Sandboxes[name]
	if !ok {
		return fmt.Errorf("sandbox %q not found", name)
	}
	sb.Policy.Revision++
	sb.Policy.Allow = nil
	sb.Policy.Deny = nil
	if err := ls.Save(); err != nil {
		return err
	}
	if sb.GatewayPID > 0 && pidAlive(sb.GatewayPID) {
		return a.Config.ReloadPolicy(sb)
	}
	return nil
}

func (a *App) Doctor(ctx context.Context) error {
	c := a.Config
	fmt.Printf("lickren %s\n", Version)
	fmt.Printf("home:            %s\n", c.Home)
	fmt.Printf("run dir:         %s\n", c.RunDir)
	fmt.Printf("containerd:      %s\n", c.ContainerdSock)
	fmt.Printf("namespace:       %s\n", c.Namespace)
	fmt.Printf("runtime:         %s\n", c.Runtime)
	fmt.Printf("snapshotter:     %s\n", c.Snapshotter)
	fmt.Printf("image:           %s\n", c.Image)
	fmt.Printf("ctr:             %s\n", c.CTR)
	fmt.Printf("gateway:         %s\n", c.GVProxy)

	var problems []string
	if p, err := exec.LookPath(c.CTR); err != nil {
		problems = append(problems, "ctr not found")
	} else {
		fmt.Printf("ctr path:        %s\n", p)
	}
	if p, err := exec.LookPath(c.GVProxy); err != nil {
		problems = append(problems, "gvproxy policy binary not found (set LICKREN_GVPROXY)")
	} else {
		fmt.Printf("gateway path:    %s\n", p)
		out, _ := exec.CommandContext(ctx, p, "--help").CombinedOutput() // #nosec G204 -- doctor probes the operator-configured gateway binary
		if !strings.Contains(string(out), "require-egress-policy") {
			problems = append(problems, "gateway does not support -require-egress-policy; build the Lickren gap patch")
		}
	}
	if c.NerdboxDir != "" {
		fmt.Printf("nerdbox dir:     %s\n", c.NerdboxDir)
		required := []string{"containerd-shim-nerdbox-v1", "nerdbox-kernel-arm64"}
		for _, f := range required {
			if _, err := os.Stat(filepath.Join(c.NerdboxDir, f)); err != nil {
				problems = append(problems, "missing "+f+" in LICKREN_NERDBOX_DIR")
			}
		}
		rootfsFound := false
		for _, f := range []string{"nerdbox-rootfs-arm64.erofs", "nerdbox-rootfs.erofs"} {
			if _, err := os.Stat(filepath.Join(c.NerdboxDir, f)); err == nil {
				rootfsFound = true
			}
		}
		if !rootfsFound {
			problems = append(problems, "missing nerdbox-rootfs*.erofs in LICKREN_NERDBOX_DIR")
		}
	} else if p, err := exec.LookPath("containerd-shim-nerdbox-v1"); err != nil {
		problems = append(problems, "containerd-shim-nerdbox-v1 not found (set LICKREN_NERDBOX_DIR)")
	} else {
		fmt.Printf("nerdbox shim:    %s\n", p)
	}
	if err := c.EnsureContainerd(ctx); err != nil {
		problems = append(problems, err.Error())
	} else {
		fmt.Println("containerd:      ready")
	}
	if err := c.EnsureImage(ctx); err != nil {
		problems = append(problems, "image: "+err.Error())
	} else {
		fmt.Println("image:           cached")
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "problem: %s\n", p)
		}
		return fmt.Errorf("%d problem(s)", len(problems))
	}
	fmt.Println("status:          ok")
	return nil
}
