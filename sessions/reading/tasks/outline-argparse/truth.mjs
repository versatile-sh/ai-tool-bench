import { createRequire } from 'node:module'

const { ArgumentParser } = createRequire(import.meta.url)('/work/repo/lib/argparse.js')
const parser = new ArgumentParser({ prog: 'tool' })
console.log(parser.add_argument('--version', { action: 'version', version: '1.0' }).help)
