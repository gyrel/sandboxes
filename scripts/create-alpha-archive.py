#!/usr/bin/env python3
"""Create a deterministic, no-clobber gzip tar archive from a verified alpha package."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import importlib.util
import os
import stat
import sys
import tarfile
import tempfile
from pathlib import Path, PurePosixPath
from typing import Optional


def load_verifier():
    verifier_path = Path(__file__).with_name("verify-alpha-package.py")
    spec = importlib.util.spec_from_file_location("alpha_package_verifier", verifier_path)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"cannot load package verifier: {verifier_path}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.verify


verify_package = load_verifier()


def package_entries(root: Path) -> list[tuple[PurePosixPath, Path, os.stat_result]]:
    entries: list[tuple[PurePosixPath, Path, os.stat_result]] = []

    def visit(directory: Path, relative: PurePosixPath) -> None:
        for name in sorted(os.listdir(directory)):
            if name in {"", ".", ".."} or "\\" in name or ":" in name:
                raise ValueError(f"non-portable package path component: {name!r}")
            if name.startswith("._"):
                raise ValueError(f"AppleDouble entry is not allowed: {relative / name}")
            path = directory / name
            rel = relative / name
            info = path.lstat()
            entries.append((rel, path, info))
            if stat.S_ISDIR(info.st_mode):
                visit(path, rel)
            elif not (stat.S_ISREG(info.st_mode) or stat.S_ISLNK(info.st_mode)):
                raise ValueError(f"unsupported package entry type: {rel}")

    entries.append((PurePosixPath("."), root, root.stat()))
    visit(root, PurePosixPath("."))
    entries.sort(key=lambda item: item[0].as_posix())
    return entries


def add_entry(archive: tarfile.TarFile, root_name: str, entry: tuple[PurePosixPath, Path, os.stat_result]) -> None:
    relative, path, info = entry
    name = root_name if relative == PurePosixPath(".") else f"{root_name}/{relative.as_posix()}"
    member = tarfile.TarInfo(name + ("/" if stat.S_ISDIR(info.st_mode) else ""))
    member.uid = 0
    member.gid = 0
    member.uname = ""
    member.gname = ""
    member.mtime = 0
    member.mode = stat.S_IMODE(info.st_mode)

    if stat.S_ISDIR(info.st_mode):
        member.type = tarfile.DIRTYPE
        archive.addfile(member)
    elif stat.S_ISLNK(info.st_mode):
        member.type = tarfile.SYMTYPE
        member.linkname = os.readlink(path)
        if "\\" in member.linkname or ":" in member.linkname:
            raise ValueError(f"non-portable symlink target: {relative}")
        archive.addfile(member)
    else:
        fd = os.open(path, os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0))
        try:
            opened = os.fstat(fd)
            if not stat.S_ISREG(opened.st_mode) or (opened.st_dev, opened.st_ino) != (info.st_dev, info.st_ino):
                raise ValueError(f"package entry changed while archiving: {relative}")
            member.type = tarfile.REGTYPE
            member.size = opened.st_size
            with os.fdopen(fd, "rb", closefd=False) as source:
                archive.addfile(member, source)
            after = os.fstat(fd)
            if (after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns) != (
                opened.st_dev,
                opened.st_ino,
                opened.st_size,
                opened.st_mtime_ns,
            ):
                raise ValueError(f"package entry changed while archiving: {relative}")
        finally:
            os.close(fd)


def validate_archive(path: Path, root_name: str, expected: list[tuple[PurePosixPath, Path, os.stat_result]]) -> int:
    expected_names = {
        root_name
        if relative == PurePosixPath(".")
        else f"{root_name}/{relative.as_posix()}"
        for relative, _, info in expected
    }
    with tarfile.open(path, "r:gz") as archive:
        members = archive.getmembers()
    names = [member.name for member in members]
    if len(names) != len(set(names)) or set(names) != expected_names:
        missing = sorted(expected_names - set(names))
        unexpected = sorted(set(names) - expected_names)
        raise ValueError(f"archive inventory mismatch; missing={missing}, unexpected={unexpected}")
    for member in members:
        if member.uid != 0 or member.gid != 0 or member.mtime != 0:
            raise ValueError(f"non-deterministic tar metadata: {member.name}")
        if not (member.isfile() or member.isdir() or member.issym()):
            raise ValueError(f"unsupported archive entry type: {member.name}")
    return len(members)


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for block in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def create_archive(package: Path, output: Path, root_name: Optional[str] = None) -> tuple[int, str]:
    package = package.resolve(strict=True)
    if not package.is_dir():
        raise ValueError("package path is not a directory")
    verify_package(package)
    archive_root = root_name or package.name
    if not archive_root or archive_root in {".", ".."} or any(char in archive_root for char in "/\\:"):
        raise ValueError("archive root name must be a single safe path component")
    output = output.absolute()
    if not output.parent.is_dir():
        raise ValueError("archive output directory does not exist")
    try:
        output.lstat()
    except FileNotFoundError:
        pass
    else:
        raise FileExistsError(f"archive output already exists: {output}")
    if output.parent.resolve() == package or package in output.parent.resolve().parents:
        raise ValueError("archive output directory must be outside the package tree")

    entries = package_entries(package)
    fd, temporary_name = tempfile.mkstemp(prefix=f".{output.name}.", suffix=".tmp", dir=output.parent)
    temporary = Path(temporary_name)
    try:
        with os.fdopen(fd, "wb") as raw:
            with gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=0) as compressed:
                with tarfile.open(fileobj=compressed, mode="w", format=tarfile.PAX_FORMAT) as archive:
                    for entry in entries:
                        add_entry(archive, archive_root, entry)
            raw.flush()
            os.fsync(raw.fileno())
        verify_package(package)
        count = validate_archive(temporary, archive_root, entries)
        os.link(temporary, output)
        temporary.unlink()
        return count, sha256_file(output)
    except BaseException:
        try:
            temporary.unlink()
        except FileNotFoundError:
            pass
        raise


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("package", type=Path, help="verified alpha package directory")
    parser.add_argument("archive", type=Path, help="new .tar.gz output path (must not exist)")
    parser.add_argument("--root-name", help="top-level directory in archive (default: package directory name)")
    args = parser.parse_args()
    try:
        count, digest = create_archive(args.package, args.archive, args.root_name)
    except (OSError, RuntimeError, ValueError, tarfile.TarError) as error:
        print(f"alpha archive creation failed: {error}", file=sys.stderr)
        return 1
    print(f"alpha archive created: {args.archive} ({count} entries, sha256 {digest})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
