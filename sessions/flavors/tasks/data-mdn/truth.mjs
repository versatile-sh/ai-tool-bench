// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/browser-data', 'utf8'))
console.log('Chrome ' + data.api.Clipboard.clipboardchange_event.__compat.support.chrome.version_added)
