import { spawnSync } from 'node:child_process'

const code = `from rich.console import Console

print(Console(force_terminal=True, _environ={"TERM": "dumb"}).size.width)`
const done = spawnSync('python3', ['-c', code], { encoding: 'utf8', env: { PYTHONPATH: '/work/repo/', PYTHONDONTWRITEBYTECODE: '1' } })
console.log(done.stdout.trim() || done.stderr)
