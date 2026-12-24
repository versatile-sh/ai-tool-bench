import { spawnSync } from 'node:child_process'

const code = `from marshmallow import fields, ValidationError

try:
    fields.Int().deserialize(None)
except ValidationError as error:
    print(error.messages[0])`
const done = spawnSync('python3', ['-c', code], { encoding: 'utf8', env: { PYTHONPATH: '/work/repo/src', PYTHONDONTWRITEBYTECODE: '1' } })
console.log(done.stdout.trim() || done.stderr)
