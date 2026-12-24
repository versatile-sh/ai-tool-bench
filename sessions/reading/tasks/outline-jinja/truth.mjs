import { spawnSync } from 'node:child_process'

const code = `import re, sys, types

safe = types.ModuleType("markupsafe")
safe.Markup = type("Markup", (str,), {})
safe.escape = safe.soft_str = str
sys.modules["markupsafe"] = safe
from jinja2 import Environment

print(re.search(r"[a-z]+_[0-9]+(?= = )", Environment().compile("{% filter upper %}x{% endfilter %}", raw=True))[0])`
const done = spawnSync('python3', ['-c', code], { encoding: 'utf8', env: { PYTHONPATH: '/work/repo/src', PYTHONDONTWRITEBYTECODE: '1' } })
console.log(done.stdout.trim() || done.stderr)
