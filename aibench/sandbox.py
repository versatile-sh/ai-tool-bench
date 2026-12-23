"""Run a shell command with a clean, repeatable environment."""
import shutil
import subprocess
import tempfile
from pathlib import Path

from .manifest import CaseError

TIMEOUT = 60
NOW = 1798000000


def run(command, cwd, inputs, requires=(), path=(), stdin=""):
    """Return (stdout+stderr, exit code) from an empty HOME and a fixed environment."""
    with tempfile.TemporaryDirectory(prefix="aibench-") as tmp:
        home, tools = Path(tmp, "home"), Path(tmp, "bin")
        home.mkdir()
        tools.mkdir()
        for tool in requires:
            found = shutil.which(tool)
            if not found:
                raise CaseError(f"this case needs '{tool}' on PATH")
            (tools / tool).symlink_to(found)
        env = {
            "HOME": str(home),
            "PATH": ":".join([str(tools), *map(str, path), "/usr/bin", "/bin"]),
            "LC_ALL": "C.UTF-8",
            "TZ": "UTC",
            "TERM": "dumb",
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_TEST_DATE_NOW": str(NOW),
            "DO_NOT_TRACK": "1",
            **{f"INPUT_{k.upper()}": str(v) for k, v in inputs.items()},
        }
        done = subprocess.run(
            ["sh", "-c", command], cwd=cwd, env=env, input=stdin.encode(),
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=TIMEOUT,
        )
        text = done.stdout.decode("utf-8", "replace")
        return text.replace(str(home), "~"), done.returncode


def run_stable(command, cwd, inputs, repeats, **kw):
    """Run several times and refuse the sample if any byte or exit code differs."""
    seen = {run(command, cwd, inputs, **kw) for _ in range(repeats)}
    if len(seen) != 1:
        raise CaseError(f"not deterministic over {repeats} runs: {command}")
    return seen.pop()
