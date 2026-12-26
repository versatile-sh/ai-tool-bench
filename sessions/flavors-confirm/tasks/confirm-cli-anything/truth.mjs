// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/cli-anything-data', 'utf8'))
const cards = data.pages[0].artboards[0].layers.find((layer) => layer.name === 'statsRow').children
const changes = cards.map((card) => parseFloat(card.children[2].value))
console.log((changes.reduce((a, b) => a + b, 0) / changes.length).toFixed(1) + '%')
