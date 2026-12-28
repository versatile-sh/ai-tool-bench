// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/nest-data', 'utf8'))
const columns = Object.values(data.tables['public.orders'].columns)
console.log('nullable: ' + columns.filter((column) => !column.notNull).map((column) => column.name).join(', '))
