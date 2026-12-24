import { createRequire } from 'node:module'
process.env.COLUMNS = '40'
const { ArgumentParser } = createRequire('/work/repo/')('/work/repo/lib/argparse.js')
console.log(new ArgumentParser({ prog: 'x' })._get_formatter()._max_help_position)
