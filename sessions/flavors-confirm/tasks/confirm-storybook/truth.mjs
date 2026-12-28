// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/storybook-data', 'utf8'))
console.log(JSON.parse(data.button.reactDocgen.props.variant.defaultValue.value))
