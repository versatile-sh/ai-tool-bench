import { createRequire } from 'node:module'
const Busboy = createRequire('/work/repo/')('/work/repo')
const busboy = new Busboy({ headers: { 'content-type': 'application/x-www-form-urlencoded' } })
busboy.on('field', (name) => console.log(name.length))
busboy.end(`${'n'.repeat(5000)}=1`)
