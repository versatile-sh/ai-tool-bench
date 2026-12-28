// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/omniroute-data', 'utf8'))
const props = data.openapi.components.schemas.GptImage26SunburstEditInput.properties
const min = (p) => p.minimum ?? p.anyOf?.find((a) => 'minimum' in a)?.minimum ?? -Infinity
console.log(Object.keys(props).sort((a, b) => min(props[b]) - min(props[a]))[0])
