#!/usr/bin/env python3
"""Compare local sbx lifecycle behavior using uniquely owned test sandboxes.

Requires an already running isolated Rheic daemon. Runs the reference and
candidate sequentially, never deletes any sandbox except one it named itself.
"""
import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile
import uuid


def invoke(argv, timeout=120):
    try:
        result = subprocess.run(argv, capture_output=True, text=True, timeout=timeout, check=False)
        return {"exit": result.returncode, "stdout": result.stdout, "stderr": result.stderr}
    except subprocess.TimeoutExpired:
        return {"timeout_seconds": timeout}


def sandbox_names(binary):
    result = invoke(binary + ["ls", "-q"], timeout=30)
    if result.get("exit") != 0:
        raise RuntimeError("cannot list sandboxes before or after test")
    return set(result["stdout"].splitlines())


def run_side(binary, label):
    name = "rheic-parity-" + uuid.uuid4().hex[:16]
    workspace = tempfile.mkdtemp(prefix="rheic-parity-")
    fixture = os.path.join(workspace, "fixture.txt")
    output = os.path.join(workspace, "roundtrip.txt")
    steps = {"sandbox_name": name}
    owns_sandbox = False
    with open(fixture, "w", encoding="utf-8") as stream:
        stream.write("synthetic parity fixture\n")
    try:
        if name in sandbox_names(binary):
            raise RuntimeError("generated sandbox name already exists")
        steps["create"] = invoke(binary + ["create", "shell", workspace, "--name", name], 300)
        owns_sandbox = steps["create"].get("exit") == 0
        if not owns_sandbox:
            steps["cleanup_note"] = "Creation failed; check this unique name for a partially created sandbox."
            return {"side": label, "steps": steps}
        cases = {
            "workspace": ["exec", name, "/bin/sh", "-c", "cat fixture.txt"],
            "exit_17": ["exec", name, "/bin/sh", "-c", "exit 17"],
            "env": ["exec", "-e", "RHEIC_PARITY=synthetic", name, "/bin/sh", "-c", 'printf "%s" "$RHEIC_PARITY"'],
            "workdir": ["exec", "-w", "/tmp", name, "/bin/sh", "-c", "pwd"],
            "missing": ["exec", name, "/rheic-parity-missing-command"],
            "copy_in": ["cp", fixture, name + ":/tmp/rheic-parity-fixture", "-L"],
            "copy_out": ["cp", name + ":/tmp/rheic-parity-fixture", output],
            "stop": ["stop", name],
            "auto_start": ["exec", name, "/bin/sh", "-c", "printf restarted"],
        }
        for step, args in cases.items():
            steps[step] = invoke(binary + args)
        if os.path.isfile(output):
            with open(output, encoding="utf-8") as stream:
                steps["roundtrip_contents"] = stream.read()
        return {"side": label, "steps": steps}
    finally:
        try:
            if owns_sandbox and name in sandbox_names(binary):
                cleanup = invoke(binary + ["rm", "--force", name])
                steps["cleanup"] = cleanup
                if cleanup.get("exit") != 0 or name in sandbox_names(binary):
                    raise RuntimeError("could not remove owned sandbox " + name)
        finally:
            shutil.rmtree(workspace)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reference", default="sbx", help="Docker sbx executable")
    parser.add_argument("--candidate", required=True, help="Rheic rsbx executable")
    parser.add_argument("--candidate-socket", required=True, help="socket for an isolated Rheic daemon")
    args = parser.parse_args()
    reference = run_side([args.reference], "reference")
    candidate = run_side([args.candidate, "--socket", args.candidate_socket], "candidate")
    expected = {"create": 0, "workspace": 0, "exit_17": 17, "env": 0, "workdir": 0,
                "missing": 127, "copy_in": 0, "copy_out": 0, "stop": 0, "auto_start": 0, "cleanup": 0}
    failures = []
    for result in (reference, candidate):
        steps = result["steps"]
        for step, expected_code in expected.items():
            if steps.get(step, {}).get("exit") != expected_code:
                failures.append(result["side"] + ":" + step)
        if steps.get("roundtrip_contents") != "synthetic parity fixture\n":
            failures.append(result["side"] + ":roundtrip_contents")
    for step in ("workspace", "env", "workdir", "missing", "auto_start"):
        if reference["steps"].get(step, {}).get("stdout") != candidate["steps"].get(step, {}).get("stdout"):
            failures.append("stdout:" + step)
    print(json.dumps({"reference": reference, "candidate": candidate, "failures": failures}, indent=2))
    return 1 if failures else 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, RuntimeError) as exc:
        print("comparison failed: " + str(exc), file=sys.stderr)
        sys.exit(1)
