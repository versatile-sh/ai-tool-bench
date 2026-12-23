"""Load and validate a case manifest."""
import re
import tomllib
from pathlib import Path

EVIDENCE = {"executed", "recorded", "published"}
ROLES = {"baseline", "control", "candidate"}


class CaseError(Exception):
    """A case that cannot give a trustworthy answer."""


def need(cond, msg):
    if not cond:
        raise CaseError(msg)


def load(path):
    """Read cases/<id>/case.toml and refuse anything ambiguous."""
    path = Path(path)
    case = tomllib.loads((path / "case.toml").read_text())
    need(case.get("id") == path.name, f"{path}: id must equal the folder name")
    for key in ("title", "question", "limits", "arms", "comparisons", "metrics", "source"):
        need(case.get(key), f"{path.name}: missing '{key}'")
    need(case["source"].get("evidence") in EVIDENCE, f"{path.name}: evidence must be one of {sorted(EVIDENCE)}")
    names = [a["name"] for a in case["arms"]]
    need(len(names) == len(set(names)), f"{path.name}: duplicate arm")
    need(all(a.get("role") in ROLES for a in case["arms"]), f"{path.name}: unknown arm role")
    need(any(a["role"] == "baseline" for a in case["arms"]), f"{path.name}: no baseline arm")
    for c in case["comparisons"]:
        need(c["arm"] in names and c["against"] in names, f"{path.name}: comparison names an unknown arm")
    for name, spec in case.get("inputs", {}).items():
        if spec["kind"] == "git":
            need(re.fullmatch(r"[0-9a-f]{40}", spec["commit"]), f"{name}: pin a full commit, not a branch or a tag")
        elif spec["kind"] in ("archive", "file"):
            need(re.fullmatch(r"[0-9a-f]{64}", spec["sha256"]), f"{name}: a download needs a sha256")
        else:
            raise CaseError(f"{name}: unknown input kind {spec['kind']}")
    case["dir"] = path
    return case
