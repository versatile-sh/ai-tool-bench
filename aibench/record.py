"""Record the replies of any command once, so that they can be measured forever."""
import json
import os
import subprocess
import tomllib
from pathlib import Path

from .manifest import need


def plan(path):
    """Read a record.toml: runs, prompts, and arms with the command that answers "$PROMPT"."""
    spec = tomllib.loads(Path(path).read_text())
    need(spec.get("runs", 0) >= 1 and spec.get("prompts") and spec.get("arms"), f"{path}: needs runs, prompts and arms")
    return spec, spec["runs"] * len(spec["prompts"]) * len(spec["arms"])


def record(path):
    """Run every prompt on every arm, rotating the order of the arms, and write recording.json beside the plan."""
    spec, _ = plan(path)
    names = [a["name"] for a in spec["arms"]]
    replies = {n: [[] for _ in spec["prompts"]] for n in names}
    for run in range(spec["runs"]):
        for i, prompt in enumerate(spec["prompts"]):
            shift = (run + i) % len(names)
            for arm in spec["arms"][shift:] + spec["arms"][:shift]:
                done = subprocess.run(
                    ["sh", "-c", arm["run"]], env={**os.environ, "PROMPT": prompt}, cwd=Path(path).parent,
                    capture_output=True, text=True, stdin=subprocess.DEVNULL,
                )
                need(done.returncode == 0 and done.stdout.strip(), f"{arm['name']} failed on prompt {i + 1}: {done.stderr[:300]}")
                replies[arm["name"]][i].append(done.stdout)
    target = Path(path).with_name("recording.json")
    body = {"commands": {a["name"]: a["run"] for a in spec["arms"]}, "prompts": spec["prompts"], "arms": replies}
    target.write_text(json.dumps(body, indent=1, ensure_ascii=False) + "\n")
    return target
