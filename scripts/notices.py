"""Collect notices for the macOS CLI and the identical app helper."""
import argparse
import os
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "THIRD_PARTY_NOTICES.md"


def go(*args):
    return subprocess.check_output(
        [os.environ.get("GO", "go"), *args], cwd=ROOT / "src/go", text=True
    ).strip()


def notice(folder):
    files = sorted(p for p in folder.iterdir() if p.is_file() and
                   p.name.upper().startswith(("LICENSE", "NOTICE", "COPYING", "PATENTS")))
    if not any(p.name.upper().startswith(("LICENSE", "COPYING")) for p in files):
        raise SystemExit(f"No license found in {folder}. Review this dependency manually.")
    return "\n\n".join(p.read_text(encoding="utf-8").strip() for p in files)


def generate():
    # Group only identical texts, including copyright lines and patent grants.
    groups = {notice(Path(go("env", "GOROOT"))): ["Go runtime and standard library"]}
    template = "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}"
    modules = go("list", "-deps", "-f", template, "./cmd/lightkeeper")
    for entry in sorted(set(modules.splitlines())):
        module, version, directory = entry.split(" ", 2)
        groups.setdefault(notice(Path(directory)), []).append(f"`{module}` {version}")

    parts = [
        "# Third-party notices",
        "Lightkeeper’s CLI and its copy inside the Mac app use the components below. "
        "Keep these notices with distributed copies. Run `make notices` to refresh this file.",
        "## Go and bundled modules",
    ]
    for body, names in groups.items():
        parts.extend(["\n".join(f"- {name}" for name in names), f"```text\n{body}\n```"])
    unicode_text = (ROOT / "docs/licenses/Unicode-3.0.txt").read_text(encoding="utf-8").strip()
    parts.extend([
        "## Unicode data",
        "Terminal text processing uses [Unicode data](https://www.unicode.org/license.txt).",
        f"```text\n{unicode_text}\n```",
    ])
    return "\n\n".join(parts) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    result = generate()
    if args.check:
        if not OUTPUT.exists() or OUTPUT.read_text(encoding="utf-8") != result:
            raise SystemExit("Third-party notices are stale. Run make notices and review the diff.")
    else:
        OUTPUT.write_text(result, encoding="utf-8")
