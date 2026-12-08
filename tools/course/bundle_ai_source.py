"""Bundle the course files for the single-binary site's source reader."""

import json
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PROJECT = ROOT / "course" / "ai-engineer"
BUNDLE = ROOT / "pkg" / "modules" / "articles" / "aisource" / "ai_source.json"


def bundle():
    paths = subprocess.check_output(
        ["git", "ls-files", "-z", "."], cwd=PROJECT
    ).decode().split("\0")
    sources = {name: (PROJECT / name).read_text() for name in paths if name}
    return json.dumps(sources, ensure_ascii=False, indent=2) + "\n"


if __name__ == "__main__":
    BUNDLE.write_text(bundle())
