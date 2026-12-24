// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/electron-abi-data', 'utf8'))
console.log(String(data.NODE_MODULE_VERSION.find((r) => r.runtime === 'electron' && r.versions === '46').modules))
