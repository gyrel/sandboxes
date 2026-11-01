# P-37 cp metadata: documented sanitize contract

Status: implementation complete; validation is unit-level plus prior live cp
E2E. Full Docker `sbx` metadata parity is **not claimed**.

## Matrix

| Metadata | Host → guest | Guest → host | Rationale |
|---|---|---|---|
| payload bytes | preserved | preserved | primary copy semantics |
| permission bits | preserved, setuid/setgid stripped | preserved | prevents privilege escalation from a shared workspace |
| uid/gid | forced to 0 in the tar header | not applied by extraction | no host identity mapping across the VM boundary |
| user/group names | cleared | ignored | avoids ambiguous guest identity |
| xattrs / ACL / SELinux labels | dropped | dropped | unsupported and unsafe to interpret across platforms |
| mtime / atime / ctime | mtime may survive; atime/ctime cleared | filesystem default | USTAR portability wins over timestamp parity |
| sparse holes | expanded to payload bytes | filesystem-dependent | bounded by the 4 GiB copy limit |
| symlinks | rejected by default; `-L` follows only top-level/nested paths proven inside a workspace | guest symlinks rejected unless `-L`, then host extraction still bounds traversal | prevents workspace escape |
| hard links | rejected | rejected | prevents inode aliasing and post-copy mutation |
| device nodes/FIFOs/sockets | rejected | rejected | prevents special-file attacks |
| entry count | 100,000 max | 100,000 max | bounded resource use |
| total bytes | 4 GiB max | 4 GiB max | bounded resource use |

## Security invariants

- Extraction uses `os.Root` and rejects absolute paths, `..`, links, unrelated
  archive entries, and replacement of a nonempty directory.
- Host source opens are nonblocking on supported Unix platforms and reject
  special files, including a FIFO reached through a followed symlink.
- The copy tar deliberately uses USTAR because BusyBox tar in the guest
  misreads GNU atime/ctime fields as path prefixes.
- A permission error, size mismatch, changed inode, or unsupported type is a
  hard failure; there is no permissive fallback.

## Decision (D8)

Keep the sanitize contract. Do not preserve ownership, xattrs, sparse layout,
hard links, or special files until a cross-platform fixture matrix and a
security review approve a partial allowlist. This is a documented parity gap,
not a silent behavior difference.

## Evidence

- `TestExtractCopyTarSanitizesMetadata` pins setuid/setgid, uid/gid, xattr and
  timestamp behavior.
- Existing tests cover traversal, link, special-file, FIFO, hardlink,
  workspace-escape and size/entry bounds.
- Prior live E2E: `cp` to an existing guest directory, `-L`, guest-to-host,
  workspace boundary, cleanup.
