# SPDX-License-Identifier: GPL-2.0-only

"""Run the pinned protocol conformance harness."""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path

PROTOCOL_TAG = "v1.0.0-draft.22"
PROTOCOL_REPO = "https://github.com/seanmcadam/octovpn-protocol.git"
PATH_FLAGS = {"--go-src", "--rust-src", "--report", "--workdir"}


def protocol_checkout() -> Path:
    override = os.environ.get("OCTOVPN_PROTOCOL_SRC")
    if override:
        return Path(override)
    dest = Path(os.environ.get("OCTOVPN_PROTOCOL_CHECKOUT", "/tmp/octovpn-protocol-conformance"))
    if not (dest / "conformance" / "__main__.py").is_file():
        if dest.exists():
            raise SystemExit(f"protocol checkout {dest} is incomplete")
        subprocess.run(
            ["git", "clone", "--depth", "1", "--branch", PROTOCOL_TAG, PROTOCOL_REPO, str(dest)],
            check=True,
        )
    return dest


def absolutize(args: list[str], base: Path) -> list[str]:
    out: list[str] = []
    i = 0
    while i < len(args):
        arg = args[i]
        out.append(arg)
        if arg in PATH_FLAGS and i + 1 < len(args):
            path = Path(args[i + 1])
            if not path.is_absolute():
                path = (base / path).resolve()
            out.append(str(path))
            i += 2
            continue
        if "=" in arg:
            flag, value = arg.split("=", 1)
            if flag in PATH_FLAGS:
                path = Path(value)
                if not path.is_absolute():
                    path = (base / path).resolve()
                out[-1] = f"{flag}={path}"
        i += 1
    return out


def main() -> int:
    root = protocol_checkout()
    env = os.environ.copy()
    env["PYTHONPATH"] = str(root)
    completed = subprocess.run(
        [sys.executable, "-m", "conformance", *absolutize(sys.argv[1:], Path.cwd())],
        cwd=root,
        env=env,
    )
    return completed.returncode


if __name__ == "__main__":
    sys.exit(main())
