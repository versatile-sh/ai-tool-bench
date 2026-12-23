"""Fetch pinned public inputs into .cache/."""
import fcntl
import hashlib
import io
import shutil
import subprocess
import tarfile
import urllib.request
from pathlib import Path

from .manifest import CaseError

CACHE = Path(__file__).resolve().parent.parent / ".cache" / "inputs"


def _git(dest, *args):
    subprocess.run(["git", "-C", str(dest), *args], check=True, capture_output=True, text=True)


def fetch(name, spec):
    """Return the local folder of one input, downloading it once even when cases run in parallel."""
    CACHE.mkdir(parents=True, exist_ok=True)
    with open(CACHE / f"{name}.lock", "w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        return _fetch(name, spec)


def _fetch(name, spec):
    key = spec.get("commit") or spec["sha256"]
    dest = CACHE / f"{name}-{key[:12]}-{spec.get('depth', 1)}"
    if dest.exists():
        return dest
    tmp = dest.with_suffix(".partial")
    shutil.rmtree(tmp, ignore_errors=True)
    tmp.mkdir(parents=True)
    if spec["kind"] == "git":
        _git(tmp, "init", "-q")
        _git(tmp, "config", "core.abbrev", "10")
        _git(tmp, "remote", "add", "origin", spec["url"])
        _git(tmp, "fetch", "-q", "--depth", str(spec.get("depth", 1)), "origin", spec["commit"])
        _git(tmp, "-c", "advice.detachedHead=false", "checkout", "-q", spec["commit"])
    else:
        blob = urllib.request.urlopen(spec["url"], timeout=60).read()
        got = hashlib.sha256(blob).hexdigest()
        if got != spec["sha256"]:
            raise CaseError(f"{name}: sha256 is {got}, the case pins {spec['sha256']}")
        if spec["kind"] == "file":
            target = tmp / name
            target.write_bytes(blob)
            target.chmod(0o755)
        else:
            with tarfile.open(fileobj=io.BytesIO(blob)) as tar:
                tar.extractall(tmp, filter="data")
    tmp.rename(dest)
    return dest


def fetch_all(case):
    return {name: fetch(name, spec) for name, spec in case.get("inputs", {}).items()}
