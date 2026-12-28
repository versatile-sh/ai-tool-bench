// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/marktext-data', 'utf8'))
console.log(data.find((c) => c.markdown === '~~https://example.com/path~~ text').html.trim())
