// Computes the answer from the page as the sides get it, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const page = readFileSync('/work/repo/label-saved', 'utf8')
const one = (find) => page.match(find)?.[1]?.trim() ?? ''

console.log(one(/class="form-check-input" checked> (\w+)/))
