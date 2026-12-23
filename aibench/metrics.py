"""Turn a text into numbers."""
import functools
import subprocess

import tiktoken


@functools.cache
def _encoding(name):
    return tiktoken.get_encoding(name)


def tokens(text, encoding="o200k_base"):
    return len(_encoding(encoding).encode(text, disallowed_special=()))


BUILTIN = {
    "tokens": tokens,
    "tokens_cl100k": lambda t: tokens(t, "cl100k_base"),
    "bytes": lambda t: len(t.encode()),
    "lines": lambda t: len(t.splitlines()),
}


def measure(spec, text):
    """Built-in metric, or any command that reads the text and prints one number."""
    if "command" in spec:
        out = subprocess.run(["sh", "-c", spec["command"]], input=text, capture_output=True, text=True, check=True)
        return float(out.stdout.strip())
    return BUILTIN[spec["name"]](text)
