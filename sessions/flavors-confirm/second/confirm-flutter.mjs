// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/flutter-data', 'utf8')
console.log(text.match(/"NumpadParenLeft": \{.*?"usb": (\d+)/s)[1])
