import { mkdirSync, writeFileSync } from 'node:fs'
import { Command } from '/work/repo/index.js'
mkdirSync('/tmp/bin')
writeFileSync('/tmp/bin/cli-deploy.js', 'console.log(process.execArgv[0].split(":").pop()); process.exit(0)')
process.execArgv = ['--inspect']
new Command('cli').executableDir('/tmp/bin').command('deploy', 'ship it').parse(['deploy'], { from: 'user' })
