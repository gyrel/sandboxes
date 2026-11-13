#!/usr/bin/env python3
"""Verify an alpha bundle's regular files and declared relative symlinks."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import stat
import sys
from pathlib import Path, PurePosixPath


HASH_LINE = re.compile(r"^([0-9a-f]{64})  (\./.+)$")


def relative_path(text: str) -> PurePosixPath:
    if not text.startswith("./"):
        raise ValueError(f"path must be package-root-relative: {text!r}")
    path = PurePosixPath(text[2:])
    if path.is_absolute() or not path.parts or any(part in {"", ".", ".."} for part in path.parts):
        raise ValueError(f"unsafe package path: {text!r}")
    return path


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for block in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def verify_runtime_artifacts(root: Path) -> None:
    """Check the pinned Linux containerd build when package metadata declares it."""
    metadata_path = root / "RUNTIME-ARTIFACTS.json"
    if not metadata_path.exists():
        return
    if not stat.S_ISREG(metadata_path.lstat().st_mode):
        raise ValueError("runtime artifact metadata is not a regular file")
    try:
        metadata = json.loads(metadata_path.read_text(encoding="utf-8"))
        containerd = metadata["containerd"]
        artifacts = (
            (containerd["binary"], containerd["binarySha256"]),
            (containerd["ctr"], containerd["ctrSha256"]),
            (containerd["patch"], containerd["patchSha256"]),
        )
    except (KeyError, TypeError, json.JSONDecodeError) as error:
        raise ValueError(f"invalid runtime artifact metadata: {error}") from error
    if (
        metadata.get("schemaVersion") != 1
        or metadata.get("platform") != "linux/arm64"
        or metadata.get("status") != "unsigned-local-alpha-candidate"
    ):
        raise ValueError("unsupported runtime artifact metadata schema or platform")
    if containerd.get("version") != "2.4.2" or not re.fullmatch(r"[0-9a-f]{40}", containerd.get("commit", "")):
        raise ValueError("runtime metadata must pin containerd 2.4.2 to a full source commit")
    for relative, expected_hash in artifacts:
        if not isinstance(relative, str) or not isinstance(expected_hash, str):
            raise ValueError("runtime artifact paths and digests must be strings")
        rel = relative_path("./" + relative.removeprefix("./"))
        if not re.fullmatch(r"[0-9a-f]{64}", expected_hash):
            raise ValueError(f"invalid runtime artifact digest: {rel}")
        path = root.joinpath(*rel.parts)
        if not stat.S_ISREG(path.lstat().st_mode) or sha256_file(path) != expected_hash:
            raise ValueError(f"runtime artifact digest mismatch: {rel}")


def verify(root: Path) -> tuple[int, int]:
    root = root.resolve(strict=True)
    if not root.is_dir():
        raise ValueError("package path is not a directory")
    for metadata_name in ("SHA256SUMS", "SYMLINKS.txt"):
        metadata = root / metadata_name
        if not stat.S_ISREG(metadata.lstat().st_mode):
            raise ValueError(f"package metadata is not a regular file: {metadata_name}")

    hashes: dict[PurePosixPath, str] = {}
    for number, line in enumerate((root / "SHA256SUMS").read_text(encoding="utf-8").splitlines(), 1):
        match = HASH_LINE.fullmatch(line)
        if not match:
            raise ValueError(f"SHA256SUMS:{number}: expected a SHA-256 and relative path")
        rel = relative_path(match.group(2))
        if rel == PurePosixPath("SHA256SUMS") or rel in hashes:
            raise ValueError(f"SHA256SUMS:{number}: duplicate or self-referencing path {rel}")
        path = root.joinpath(*rel.parts)
        info = path.lstat()
        if not stat.S_ISREG(info.st_mode):
            raise ValueError(f"checksum entry is not a regular file: {rel}")
        if sha256_file(path) != match.group(1):
            raise ValueError(f"checksum mismatch: {rel}")
        hashes[rel] = match.group(1)

    symlinks: dict[PurePosixPath, str] = {}
    for number, line in enumerate((root / "SYMLINKS.txt").read_text(encoding="utf-8").splitlines(), 1):
        fields = line.split("\t")
        if len(fields) != 2:
            raise ValueError(f"SYMLINKS.txt:{number}: expected relative path, TAB, and target")
        rel = relative_path(fields[0])
        target = PurePosixPath(fields[1])
        if target.is_absolute() or not target.parts or any(part in {"", ".", ".."} for part in target.parts):
            raise ValueError(f"SYMLINKS.txt:{number}: unsafe link target {fields[1]!r}")
        if rel in symlinks:
            raise ValueError(f"SYMLINKS.txt:{number}: duplicate path {rel}")
        path = root.joinpath(*rel.parts)
        info = path.lstat()
        if not stat.S_ISLNK(info.st_mode) or path.readlink().as_posix() != fields[1]:
            raise ValueError(f"symlink target mismatch: {rel}")
        resolved = path.resolve(strict=True)
        if not resolved.is_relative_to(root) or not resolved.is_file():
            raise ValueError(f"symlink escapes package or does not resolve to a file: {rel}")
        symlinks[rel] = fields[1]

    actual_files: set[PurePosixPath] = set()
    actual_symlinks: set[PurePosixPath] = set()
    for path in root.rglob("*"):
        rel = PurePosixPath(path.relative_to(root).as_posix())
        info = path.lstat()
        if stat.S_ISLNK(info.st_mode):
            actual_symlinks.add(rel)
        elif stat.S_ISREG(info.st_mode) and rel != PurePosixPath("SHA256SUMS"):
            actual_files.add(rel)
        elif not (stat.S_ISREG(info.st_mode) or stat.S_ISDIR(info.st_mode)):
            raise ValueError(f"unsupported package entry type: {rel}")

    if actual_files != set(hashes):
        missing = sorted(str(path) for path in actual_files - set(hashes))
        extra = sorted(str(path) for path in set(hashes) - actual_files)
        raise ValueError(f"file inventory mismatch; unlisted={missing}, absent={extra}")
    if actual_symlinks != set(symlinks):
        missing = sorted(str(path) for path in actual_symlinks - set(symlinks))
        extra = sorted(str(path) for path in set(symlinks) - actual_symlinks)
        raise ValueError(f"symlink inventory mismatch; undeclared={missing}, absent={extra}")

    verify_runtime_artifacts(root)

    return len(hashes), len(symlinks)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("package", nargs="?", type=Path, default=Path.cwd(), help="extracted package root (default: current directory)")
    args = parser.parse_args()
    try:
        files, links = verify(args.package)
    except (OSError, ValueError) as error:
        print(f"alpha package verification failed: {error}", file=sys.stderr)
        return 1
    print(f"alpha package verified: {files} regular files and {links} symlinks")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
