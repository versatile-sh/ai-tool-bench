import Module, { createRequire } from 'node:module'
const load = Module._load
Module._load = (name, ...rest) => name === 'side-channel' ? () => new Map() : name === 'es-define-property' ? Object.defineProperty : load(name, ...rest)
const parse = createRequire('/work/repo/')('/work/repo/lib/parse.js')
for (let n = 0; ; n++) if (!Array.isArray(parse(`a[${n}]=x`).a)) { console.log(n); break }
