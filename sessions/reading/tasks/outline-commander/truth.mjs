import { writeFileSync } from 'node:fs'

const { Command } = await import('/work/repo/index.js')
writeFileSync('/tmp/cli-build.cjs', 'console.log(process.execArgv.join(" "))')
process.execArgv.push('--inspect')
new Command('cli').executableDir('/tmp').command('build', 'a separate program', { executableFile: 'cli-build.cjs' }).parse(['node', '/tmp/cli.js', 'build'])
