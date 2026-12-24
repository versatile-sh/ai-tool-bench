import { resolve } from 'node:path'

/** The folder that holds the result files, case files and documents. `BENCH_DATA` points it at another copy. */
export const dataRoot = (): string => resolve(process.env['BENCH_DATA'] ?? resolve(process.cwd(), '../..'))
