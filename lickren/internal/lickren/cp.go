package lickren

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Every sandbox has a private host directory mounted at guestExchange. Copy
// operations stage data there, so they work in mountless sandboxes without
// relying on ctr's stdin EOF behaviour.
const guestExchange = "/tmp/lickren-exchange"

func (a *App) Copy(ctx context.Context, src, dst string) error {
	srcSandbox, srcPath, srcIsGuest := splitSandboxPath(src)
	dstSandbox, dstPath, dstIsGuest := splitSandboxPath(dst)
	if srcIsGuest == dstIsGuest {
		return errors.New("one side of a copy must be SANDBOX:PATH")
	}
	if srcSandbox != "" && dstSandbox != "" {
		return errors.New("copying directly between two sandboxes is not supported")
	}
	guestSide := srcSandbox
	guestPath := srcPath
	if dstSandbox != "" {
		guestSide = dstSandbox
		guestPath = dstPath
	}
	if guestSide == "" || !filepath.IsAbs(guestPath) {
		return errors.New("the sandbox path must be absolute and include a sandbox name")
	}
	if containsParent(guestPath) {
		return errors.New("sandbox path must not contain '..'")
	}
	if err := a.ensureRunning(ctx, guestSide); err != nil {
		return err
	}
	sb, err := a.Get(guestSide)
	if err != nil {
		return err
	}
	if srcIsGuest {
		return a.copyFromGuest(ctx, sb, srcPath, dst)
	}
	return a.copyToGuest(ctx, sb, src, dstPath)
}

func splitSandboxPath(s string) (sandbox, p string, guest bool) {
	i := strings.Index(s, ":")
	if i <= 0 {
		return "", s, false
	}
	if i == 1 && len(s) > 2 && (s[2] == '\\' || s[2] == '/') {
		return "", s, false
	}
	return s[:i], s[i+1:], true
}

func containsParent(p string) bool {
	for _, part := range strings.Split(filepath.ToSlash(p), "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

func (a *App) ensureRunning(ctx context.Context, name string) error {
	sb, err := a.Get(name)
	if err != nil {
		return err
	}
	if a.Config.TaskRunning(ctx, sb.ContainerID) {
		return nil
	}
	return a.Start(ctx, name)
}

func (a *App) copyToGuest(ctx context.Context, sb *Sandbox, hostSrc, guestDst string) error {
	abs, err := filepath.Abs(hostSrc)
	if err != nil {
		return err
	}
	if abs == "/" {
		return errors.New("refusing to copy the host root directory")
	}
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	id := randomHex(6)
	stage := filepath.Join(a.Config.ExchangeDir(sb.Name), "cp-"+id)
	if err := os.MkdirAll(stage, 0o700); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if err := copyPath(abs, filepath.Join(stage, filepath.Base(abs))); err != nil {
		return err
	}
	base := filepath.Base(abs)
	dest := guestDst
	if info.IsDir() || strings.HasSuffix(guestDst, "/") {
		dest = pathJoin(guestDst, base)
		if _, err := a.execRaw(ctx, sb, []string{"/bin/mkdir", "-p", guestDst}, "/", nil, false, ""); err != nil {
			return err
		}
	}
	if _, err := a.execRaw(ctx, sb, []string{"/bin/mkdir", "-p", pathDir(dest)}, "/", nil, false, ""); err != nil {
		return err
	}
	script := fmt.Sprintf("rm -rf %s && cp -a %s %s", shellQuote(dest), shellQuote(pathJoin(guestExchange, "cp-"+id, base)), shellQuote(dest))
	if _, err := a.execRaw(ctx, sb, []string{"/bin/sh", "-c", script}, "/", nil, false, ""); err != nil {
		return err
	}
	return nil
}

func (a *App) copyFromGuest(ctx context.Context, sb *Sandbox, guestSrc, hostDst string) error {
	id := randomHex(6)
	stageGuest := pathJoin(guestExchange, "cp-"+id)
	stageHost := filepath.Join(a.Config.ExchangeDir(sb.Name), "cp-"+id)
	script := fmt.Sprintf("rm -rf %s && mkdir -p %s && cp -a %s %s && chmod -R u+rwX %s",
		shellQuote(stageGuest), shellQuote(stageGuest), shellQuote(guestSrc), shellQuote(stageGuest), shellQuote(stageGuest))
	if _, err := a.execRaw(ctx, sb, []string{"/bin/sh", "-c", script}, "/", nil, false, ""); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stageHost) }()
	base := pathBase(guestSrc)
	if base == "/" || base == "." || base == ".." {
		return errors.New("refusing to copy the guest root directory")
	}
	src := filepath.Join(stageHost, base)
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(hostDst)
	if err != nil {
		return err
	}
	if info.IsDir() || strings.HasSuffix(hostDst, "/") || isDir(abs) {
		abs = filepath.Join(abs, base)
	}
	return copyPath(src, abs)
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func pathJoin(parts ...string) string {
	return filepath.ToSlash(filepath.Join(parts...))
}
func pathDir(p string) string  { return filepath.ToSlash(filepath.Dir(p)) }
func pathBase(p string) string { return filepath.Base(p) }

func copyPath(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to copy symlink %s", src)
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyPath(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("unsupported file type for %s", src)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	in, err := os.Open(src) // #nosec G304 -- src is a validated copy source
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm()) // #nosec G304 -- dst is a validated copy destination
	if err != nil {
		return err
	}
	_, cerr := io.Copy(out, in)
	if err := out.Close(); cerr == nil {
		cerr = err
	}
	return cerr
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
