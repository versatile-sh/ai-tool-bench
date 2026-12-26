import { createServer } from 'node:http'
import { connect } from 'node:net'

const hosts = process.argv.slice(2)
const refuse = (host) => console.log(`refused ${host}`)
const server = createServer((req, res) => {
  refuse(req.headers.host ?? 'nobody')
  res.writeHead(403).end()
})
server.on('connection', (near) => near.on('error', () => near.destroy()))
server.on('clientError', (_, near) => near.destroy())
server.on('connect', (req, near, head) => {
  if (!hosts.includes(req.url)) {
    refuse(req.url)
    return near.destroy()
  }
  const at = req.url.lastIndexOf(':')
  const far = connect(Number(req.url.slice(at + 1)), req.url.slice(0, at))
  far.on('error', () => near.destroy())
  near.on('error', () => far.destroy())
  near.on('close', () => far.destroy())
  far.on('connect', () => {
    near.write('HTTP/1.1 200 Connection established\r\n\r\n')
    far.write(head)
    far.pipe(near).pipe(far)
  })
})
server.listen(3128, () => console.log('open'))
