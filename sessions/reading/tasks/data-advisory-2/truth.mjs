// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/advisory-data', 'utf8'))
const lines = data.affected.filter((a) => a.package.name === 'com.vaadin:vaadin').flatMap((a) => a.ranges).map((r) => Object.assign({}, ...r.events))
console.log(lines.filter((e) => e.introduced === '24.10.0').map((e) => e.fixed).join(' or '))
