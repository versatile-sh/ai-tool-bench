// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/editor-data', 'utf8'))
console.log(data.version === '1.151.1' && data.nativeBuild.runtime === 'electron' ? data.nativeBuild.target : 'another file')
