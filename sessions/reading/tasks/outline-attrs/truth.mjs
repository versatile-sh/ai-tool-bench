import { spawnSync } from 'node:child_process'

const code = `import attr

@attr.s
class Node:
    next = attr.ib(default=None)

node = Node()
node.next = node
print(repr(node))`
const done = spawnSync('python3', ['-c', code], { encoding: 'utf8', env: { PYTHONPATH: '/work/repo/src', PYTHONDONTWRITEBYTECODE: '1' } })
console.log(done.stdout.trim() || done.stderr)
