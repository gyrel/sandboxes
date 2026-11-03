package lickren

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRule(t *testing.T) {
	r, err := ParseRule("10.0.0.0/8:443")
	if err != nil {
		t.Fatal(err)
	}
	if r.Protocol != "tcp" || r.CIDR != "10.0.0.0/8" || r.Port != 443 {
		t.Fatalf("unexpected rule: %+v", r)
	}
	r, err = ParseRule("udp:1.2.3.4/32:53")
	if err != nil {
		t.Fatal(err)
	}
	if r.Protocol != "udp" || r.Port != 53 {
		t.Fatalf("unexpected udp rule: %+v", r)
	}
	if _, err := ParseRule("::1/128:443"); err == nil {
		t.Fatal("IPv6 must be rejected by the IPv4-only gateway")
	}
}

func TestParsePublish(t *testing.T) {
	p, err := ParsePublish("8080:3000")
	if err != nil {
		t.Fatal(err)
	}
	if p.Host != 8080 || p.Guest != 3000 || p.Proto != "tcp" {
		t.Fatalf("unexpected port: %+v", p)
	}
	if _, err := ParsePublish("0:3000"); err == nil {
		t.Fatal("port zero must be rejected")
	}
}

func TestValidateName(t *testing.T) {
	for _, name := range []string{"a", "my-sandbox", "x1"} {
		if err := ValidateName(name); err != nil {
			t.Fatalf("%q should be valid: %v", name, err)
		}
	}
	for _, name := range []string{"", "Upper", "a_b", "-x", "x-", strings.Repeat("a", 49)} {
		if err := ValidateName(name); err == nil {
			t.Fatalf("%q should be rejected", name)
		}
	}
}

func TestGatewayYAMLContainsPolicyAndNoSecrets(t *testing.T) {
	c := &Config{Home: t.TempDir(), RunDir: t.TempDir()}
	sb := &Sandbox{
		Name:   "demo",
		Policy: Policy{Revision: 3, Allow: []Rule{{Protocol: "tcp", CIDR: "10.0.0.0/8", Port: 443}}},
		Ports:  []Port{{Host: 8080, Guest: 3000, Proto: "tcp"}},
	}
	got := gatewayYAML(c, sb)
	for _, want := range []string{`revision: "3"`, `sandboxID: "demo"`, `cidr: "10.0.0.0/8"`, `port: 443`, `"127.0.0.1:8080": "192.168.127.3:3000"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("gateway YAML missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "token") {
		t.Fatalf("gateway YAML must not contain secret material:\n%s", got)
	}
}

func TestSplitSandboxPath(t *testing.T) {
	s, p, g := splitSandboxPath("demo:/tmp/x")
	if s != "demo" || p != "/tmp/x" || !g {
		t.Fatalf("unexpected split: %q %q %v", s, p, g)
	}
	if _, _, g := splitSandboxPath("/tmp/x"); g {
		t.Fatal("plain path must not be guest")
	}
}

func TestCopyPath(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("world"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyPath(src, filepath.Join(dst, "out")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "out", "sub", "b.txt")) // #nosec G304 -- test-owned temporary path
	if err != nil || string(data) != "world" {
		t.Fatalf("copy failed: %v %q", err, data)
	}
}
