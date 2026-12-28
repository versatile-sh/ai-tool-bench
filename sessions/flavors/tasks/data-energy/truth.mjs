// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/power-price-data', 'utf8'))
console.log(data.sort((a, b) => a.TariffUsage - b.TariffUsage)[0].Timestamp.slice(11, 16) + ' UTC')
