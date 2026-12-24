import { spawnSync } from 'node:child_process'

const code = `import click

@click.group()
def cli():
    pass

@cli.command(help="a " * 200)
def run():
    pass

print(len(cli.shell_complete(click.Context(cli), "r")[0].help))`
const done = spawnSync('python3', ['-c', code], { encoding: 'utf8', env: { PYTHONPATH: '/work/repo/src', PYTHONDONTWRITEBYTECODE: '1' } })
console.log(done.stdout.trim() || done.stderr)
