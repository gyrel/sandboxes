package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	lickren "github.com/lickren/lickren/internal/lickren"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 1
	}
	app, err := lickren.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lickren:", err)
		return 1
	}
	ctx := context.Background()
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(lickren.Version)
		return 0
	case "doctor":
		if err := app.Doctor(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "lickren doctor:", err)
			return 1
		}
		return 0
	case "create":
		return cmdCreate(ctx, app, rest)
	case "run":
		return cmdRun(ctx, app, rest)
	case "ls", "list":
		return cmdList(ctx, app, rest)
	case "start":
		return cmdStart(ctx, app, rest)
	case "stop":
		return cmdStop(ctx, app, rest)
	case "rm", "remove":
		return cmdRemove(ctx, app, rest)
	case "exec":
		return cmdExec(ctx, app, rest)
	case "cp":
		return cmdCopy(ctx, app, rest)
	case "policy":
		return cmdPolicy(ctx, app, rest)
	case "ports":
		return cmdPorts(ctx, app, rest)
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		usage()
		return 1
	}
}

func usage() {
	fmt.Print(`lickren - local microVM sandboxes for coding agents

Usage:
  lickren create [flags] [WORKSPACE...]
  lickren run    [flags] [WORKSPACE...]
  lickren ls     [--json]
  lickren start  NAME
  lickren stop   NAME
  lickren rm     [-f] NAME...
  lickren exec   [-it] [-w DIR] [-e K=V] NAME CMD [ARG...]
  lickren cp     SRC DST        (one side is NAME:/absolute/path)
  lickren policy ls NAME
  lickren policy allow|deny NAME CIDR[:PORT]
  lickren policy clear NAME
  lickren ports  NAME
  lickren doctor
  lickren version

Environment:
  LICKREN_HOME          state directory (default ~/.lickren)
  LICKREN_RUN_DIR       short runtime directory for sockets
  LICKREN_NERDBOX_DIR   directory with the nerdbox shim, kernel, and EROFS rootfs
  LICKREN_LIBKRUN_PATH  directory containing libkrun
  LICKREN_GVPROXY       Lickren policy gateway binary
  LICKREN_IMAGE         default image (alpine:3.22)
  LICKREN_CONTAINERD    use an existing containerd socket instead of starting one
`)
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func commonFlags(fs *flag.FlagSet, name, agent, image *string, cpus *uint, memory *uint, envs, allows, publishes *stringList, privileged *bool) {
	fs.StringVar(name, "name", "", "sandbox name")
	fs.StringVar(agent, "agent", "shell", "agent label")
	fs.StringVar(image, "image", "", "template image")
	fs.StringVar(image, "template", "", "template image (alias for --image)")
	fs.UintVar(cpus, "cpus", 2, "vCPUs")
	fs.UintVar(memory, "memory", 1024, "memory in MiB")
	fs.Var(envs, "env", "KEY=VALUE (repeatable)")
	fs.Var(allows, "allow", "CIDR[:PORT] TCP allow rule (repeatable); prefix udp: for UDP")
	fs.Var(publishes, "publish", "HOST_PORT:GUEST_PORT (repeatable)")
	fs.BoolVar(privileged, "privileged", false, "run the guest workload with full VM capabilities (needed for in-guest dockerd)")
}

func buildOptions(name, agent, image string, cpus, memory uint, envs, allows, publishes stringList, workspaces []string, privileged bool) (lickren.CreateOptions, error) {
	if cpus > 255 {
		return lickren.CreateOptions{}, fmt.Errorf("cpus must be <= 255")
	}
	if memory > uint(^uint32(0)) {
		return lickren.CreateOptions{}, fmt.Errorf("memory MiB exceeds uint32")
	}
	opts := lickren.CreateOptions{
		Name: name, Agent: agent, Image: image,
		Workspaces: workspaces, Env: envs,
		CPU: uint8(cpus), MemoryMiB: uint32(memory), Privileged: privileged,
	}
	for _, a := range allows {
		r, err := lickren.ParseRule(a)
		if err != nil {
			return opts, err
		}
		opts.Allow = append(opts.Allow, r)
	}
	for _, p := range publishes {
		port, err := lickren.ParsePublish(p)
		if err != nil {
			return opts, err
		}
		opts.Ports = append(opts.Ports, port)
	}
	return opts, nil
}

func autoName(agent string) string {
	if agent == "" {
		agent = "sandbox"
	}
	s := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '-'
	}, strings.ToLower(agent))
	return strings.Trim(s, "-") + "-" + fmt.Sprintf("%d", time.Now().Unix()%100000)
}

func cmdCreate(ctx context.Context, app *lickren.App, args []string) int {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	var name, agent, image string
	var cpus, memory uint
	var envs, allows, publishes stringList
	var privileged bool
	commonFlags(fs, &name, &agent, &image, &cpus, &memory, &envs, &allows, &publishes, &privileged)
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if name == "" {
		name = autoName(agent)
	}
	opts, err := buildOptions(name, agent, image, cpus, memory, envs, allows, publishes, fs.Args(), privileged)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sb, err := app.Create(ctx, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lickren create:", err)
		return 1
	}
	fmt.Println(sb.Name)
	return 0
}

func cmdRun(ctx context.Context, app *lickren.App, args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	var name, agent, image string
	var cpus, memory uint
	var envs, allows, publishes stringList
	var detach, rm, mountless, privileged bool
	commonFlags(fs, &name, &agent, &image, &cpus, &memory, &envs, &allows, &publishes, &privileged)
	fs.BoolVar(&detach, "detach", false, "start without attaching")
	fs.BoolVar(&detach, "d", false, "start without attaching")
	fs.BoolVar(&rm, "rm", false, "remove the sandbox when the shell exits")
	fs.BoolVar(&mountless, "mountless", false, "do not mount a host workspace")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	workspaces := fs.Args()
	if !mountless && len(workspaces) == 0 {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		workspaces = []string{cwd}
	}
	if mountless {
		workspaces = nil
	}
	if name == "" {
		for _, sb := range mustList(ctx, app) {
			if sb.Workspace == first(workspaces) && sb.Agent == agent {
				name = sb.Name
				break
			}
		}
	}
	if name == "" {
		name = autoName(agent)
	}
	exists := false
	if _, err := app.Get(name); err == nil {
		exists = true
	}
	if !exists {
		opts, err := buildOptions(name, agent, image, cpus, memory, envs, allows, publishes, workspaces, privileged)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if _, err := app.Create(ctx, opts); err != nil {
			fmt.Fprintln(os.Stderr, "lickren run:", err)
			return 1
		}
	}
	if detach {
		if err := app.Start(ctx, name); err != nil {
			fmt.Fprintln(os.Stderr, "lickren run:", err)
			return 1
		}
		fmt.Println(name)
		return 0
	}
	if rm && exists {
		fmt.Fprintln(os.Stderr, "lickren run: --rm is only valid when this invocation creates the sandbox")
		return 1
	}
	tty := isTerminal()
	code, err := app.Exec(ctx, name, []string{"/bin/sh"}, "", envs, tty, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "lickren run:", err)
		return 1
	}
	if rm {
		if err := app.Remove(ctx, []string{name}, true); err != nil {
			fmt.Fprintln(os.Stderr, "lickren rm:", err)
		}
	}
	return code
}

func cmdList(ctx context.Context, app *lickren.App, args []string) int {
	fs := flag.NewFlagSet("ls", flag.ContinueOnError)
	var asJSON bool
	fs.BoolVar(&asJSON, "json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	list, err := app.List(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	if asJSON {
		_ = json.NewEncoder(os.Stdout).Encode(list)
		return 0
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "SANDBOX\tAGENT\tSTATUS\tWORKSPACE\tPORTS\tCREATED")
	for _, sb := range list {
		ports := []string{}
		for _, p := range sb.Ports {
			ports = append(ports, fmt.Sprintf("127.0.0.1:%d->%d/%s", p.Host, p.Guest, p.Proto))
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", sb.Name, sb.Agent, sb.Status, sb.Workspace, strings.Join(ports, ","), sb.Created.Format(time.RFC3339))
	}
	_ = w.Flush()
	return 0
}

func cmdStart(ctx context.Context, app *lickren.App, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: lickren start NAME")
		return 1
	}
	if err := app.Start(ctx, args[0]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(args[0])
	return 0
}

func cmdStop(ctx context.Context, app *lickren.App, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: lickren stop NAME")
		return 1
	}
	if err := app.Stop(ctx, args[0]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(args[0])
	return 0
}

func cmdRemove(ctx context.Context, app *lickren.App, args []string) int {
	fs := flag.NewFlagSet("rm", flag.ContinueOnError)
	var force bool
	fs.BoolVar(&force, "force", false, "do not prompt")
	fs.BoolVar(&force, "f", false, "do not prompt")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	names := fs.Args()
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "usage: lickren rm [-f] NAME...")
		return 1
	}
	if !force && !isTerminal() {
		fmt.Fprintln(os.Stderr, "refusing to remove without --force in a non-interactive terminal")
		return 1
	}
	if !force {
		fmt.Printf("Remove %s? [y/N] ", strings.Join(names, ", "))
		var answer string
		_, _ = fmt.Fscanln(os.Stdin, &answer)
		if strings.ToLower(answer) != "y" && strings.ToLower(answer) != "yes" {
			return 1
		}
	}
	if err := app.Remove(ctx, names, force); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdExec(ctx context.Context, app *lickren.App, args []string) int {
	fs := flag.NewFlagSet("exec", flag.ContinueOnError)
	var cwd, user string
	var tty bool
	var envs stringList
	fs.BoolVar(&tty, "t", false, "allocate a TTY")
	fs.BoolVar(&tty, "tty", false, "allocate a TTY")
	fs.BoolVar(&tty, "i", false, "interactive (accepted for compatibility)")
	fs.StringVar(&cwd, "w", "", "working directory")
	fs.StringVar(&cwd, "workdir", "", "working directory")
	fs.StringVar(&user, "u", "", "user")
	fs.Var(&envs, "e", "KEY=VALUE (repeatable)")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	rest := fs.Args()
	if len(rest) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lickren exec [flags] NAME CMD [ARG...]")
		return 1
	}
	for _, e := range envs {
		if !strings.Contains(e, "=") {
			fmt.Fprintf(os.Stderr, "invalid env %q\n", e)
			return 1
		}
	}
	code, err := app.Exec(ctx, rest[0], rest[1:], cwd, envs, tty, user)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return code
}

func cmdCopy(ctx context.Context, app *lickren.App, args []string) int {
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: lickren cp SRC DST")
		return 1
	}
	if err := app.Copy(ctx, args[0], args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdPolicy(ctx context.Context, app *lickren.App, args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lickren policy ls|allow|deny NAME [CIDR[:PORT]]")
		return 1
	}
	switch args[0] {
	case "ls":
		sb, err := app.Get(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("revision %d\n", sb.Policy.Revision)
		for _, r := range sb.Policy.Allow {
			fmt.Printf("allow %s %s port=%d\n", r.Protocol, r.CIDR, r.Port)
		}
		for _, r := range sb.Policy.Deny {
			fmt.Printf("deny  %s %s port=%d\n", r.Protocol, r.CIDR, r.Port)
		}
		return 0
	case "allow", "deny":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: lickren policy allow|deny NAME CIDR[:PORT]")
			return 1
		}
		if err := app.Allow(ctx, args[1], args[2], args[0] == "deny"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "clear":
		if err := app.ClearPolicy(ctx, args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(os.Stderr, "usage: lickren policy ls|allow|deny")
		return 1
	}
}

func cmdPorts(ctx context.Context, app *lickren.App, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: lickren ports NAME")
		return 1
	}
	sb, err := app.Get(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, p := range sb.Ports {
		fmt.Printf("127.0.0.1:%d -> %d/%s\n", p.Host, p.Guest, p.Proto)
	}
	return 0
}

func mustList(ctx context.Context, app *lickren.App) []*lickren.Sandbox {
	list, _ := app.List(ctx)
	return list
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func isTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func init() {
	// Keep paths tidy for tests that set a relative LICKREN_HOME.
	if home := os.Getenv("LICKREN_HOME"); home != "" && !filepath.IsAbs(home) {
		abs, err := filepath.Abs(home)
		if err == nil {
			_ = os.Setenv("LICKREN_HOME", abs)
		}
	}
}
