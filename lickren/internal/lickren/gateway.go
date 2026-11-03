package lickren

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func gatewayMAC(name string) string {
	sum := sha256.Sum256([]byte(name))
	return fmt.Sprintf("fa:43:25:%02x:%02x:%02x", sum[0], sum[1], sum[2])
}

func q(s string) string { return strconv.Quote(s) }

func gatewayYAML(c *Config, sb *Sandbox) string {
	var b strings.Builder
	b.WriteString("stack:\n")
	fmt.Fprintf(&b, "  subnet: 192.168.127.0/24\n")
	fmt.Fprintf(&b, "  gatewayIP: 192.168.127.1\n")
	fmt.Fprintf(&b, "  deviceIP: 192.168.127.2\n")
	fmt.Fprintf(&b, "  hostIP: 192.168.127.254\n")
	fmt.Fprintf(&b, "  mtu: 1500\n")
	if c.DNSUpstream != "" {
		fmt.Fprintf(&b, "  dnsUpstream: %s\n", q(c.DNSUpstream))
	}
	fmt.Fprintf(&b, "  nat:\n    192.168.127.254: 127.0.0.1\n")
	fmt.Fprintf(&b, "  gatewayVirtualIPs:\n    - 192.168.127.254\n")
	if len(sb.Ports) > 0 {
		b.WriteString("  forwards:\n")
		for _, p := range sb.Ports {
			if p.Proto != "" && p.Proto != "tcp" {
				continue
			}
			host := fmt.Sprintf("127.0.0.1:%d", p.Host)
			guest := fmt.Sprintf("192.168.127.3:%d", p.Guest)
			fmt.Fprintf(&b, "    %s: %s\n", q(host), q(guest))
		}
	}
	b.WriteString("  egressPolicy:\n")
	fmt.Fprintf(&b, "    revision: %s\n", q(strconv.Itoa(sb.Policy.Revision)))
	fmt.Fprintf(&b, "    sandboxID: %s\n", q(sb.Name))
	fmt.Fprintf(&b, "    auditLog: %s\n", q(c.AuditPath(sb.Name)))
	writeRules := func(name string, rules []Rule) {
		if len(rules) == 0 {
			return
		}
		fmt.Fprintf(&b, "    %s:\n", name)
		for _, r := range rules {
			fmt.Fprintf(&b, "      - protocol: %s\n", q(r.Protocol))
			if r.CIDR != "" {
				fmt.Fprintf(&b, "        cidr: %s\n", q(r.CIDR))
			}
			if r.Port != 0 {
				fmt.Fprintf(&b, "        port: %d\n", r.Port)
			}
		}
	}
	writeRules("allow", sb.Policy.Allow)
	writeRules("deny", sb.Policy.Deny)
	return b.String()
}

func writeGatewayConfig(c *Config, sb *Sandbox) error {
	if err := os.MkdirAll(filepath.Dir(c.GatewayConfigPath(sb.Name)), 0o700); err != nil {
		return err
	}
	return os.WriteFile(c.GatewayConfigPath(sb.Name), []byte(gatewayYAML(c, sb)), 0o600)
}

func (c *Config) StartGateway(ctx context.Context, sb *Sandbox) error {
	if sb.GatewaySocket == "" {
		sb.GatewaySocket = c.GatewaySocketPath(sb.Name)
	}
	if err := ensureShortSocketPath(sb.GatewaySocket); err != nil {
		return err
	}
	if err := writeGatewayConfig(c, sb); err != nil {
		return err
	}
	_ = os.Remove(sb.GatewaySocket)
	log, err := os.OpenFile(c.GatewayLogPath(sb.Name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, c.GVProxy, // #nosec G204 -- GVProxy is an operator-configured local binary
		"-config", c.GatewayConfigPath(sb.Name),
		"-require-egress-policy",
		"-listen-vfkit", "unixgram://"+sb.GatewaySocket,
	)
	cmd.Env = c.Env()
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = log.Close()
		return fmt.Errorf("start gateway: %w", err)
	}
	pid := cmd.Process.Pid
	_ = cmd.Process.Release()
	_ = log.Close()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sb.GatewaySocket); err == nil {
			sb.GatewayPID = pid
			return nil
		}
		if !pidAlive(pid) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	_ = killPID(pid, syscall.SIGKILL)
	return fmt.Errorf("gateway did not create %s; see %s", sb.GatewaySocket, c.GatewayLogPath(sb.Name))
}

func (c *Config) StopGateway(sb *Sandbox) {
	if sb == nil {
		return
	}
	if sb.GatewayPID > 0 && processIsGateway(sb.GatewayPID) {
		_ = killPID(sb.GatewayPID, syscall.SIGTERM)
		for i := 0; i < 20; i++ {
			if !pidAlive(sb.GatewayPID) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if pidAlive(sb.GatewayPID) {
			_ = killPID(sb.GatewayPID, syscall.SIGKILL)
		}
	}
	sb.GatewayPID = 0
	if sb.GatewaySocket != "" {
		_ = os.Remove(sb.GatewaySocket)
	}
}

func (c *Config) ReloadPolicy(sb *Sandbox) error {
	if sb.GatewayPID == 0 || !pidAlive(sb.GatewayPID) {
		return errors.New("gateway is not running")
	}
	if err := writeGatewayConfig(c, sb); err != nil {
		return err
	}
	if err := syscall.Kill(sb.GatewayPID, syscall.SIGHUP); err != nil {
		return fmt.Errorf("SIGHUP gateway: %w", err)
	}
	return nil
}

func ensureShortSocketPath(path string) error {
	// Darwin's sockaddr_un sun_path is 104 bytes; Linux is usually 108.
	if len(path) > 100 {
		return fmt.Errorf("unix socket path is too long (%d bytes): %s", len(path), path)
	}
	return nil
}

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

func killPID(pid int, sig syscall.Signal) error {
	if pid <= 0 {
		return nil
	}
	return syscall.Kill(pid, sig)
}

func processIsGateway(pid int) bool {
	out, err := exec.CommandContext(context.Background(), "ps", "-p", strconv.Itoa(pid), "-o", "command=").Output() // #nosec G204 -- fixed ps invocation for a local PID
	if err != nil {
		return false
	}
	cmd := string(out)
	return strings.Contains(cmd, "gvproxy")
}
