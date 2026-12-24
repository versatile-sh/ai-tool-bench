import { createRequire } from 'node:module'
const valid = createRequire('/work/repo/')('/work/repo/functions/valid.js')
let most = 0
for (let n = 1; n < 1000; n++) if (valid('0.0.0+' + 'a'.repeat(n))) most = n
console.log(most)
