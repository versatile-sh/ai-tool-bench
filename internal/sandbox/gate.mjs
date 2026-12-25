import { createServer } from 'node:http'
import { connect } from 'node:net'

const hosts = process.argv.slice(2)
const refuse = (host) => console.log(`refused ${host}`)
const server = createServer((req, res) => {
  refuse(req.headers.host ?? 'nobody')
  res.writeHead(403).end()
})
server.on('connect', (req, near, head) => {
  if (!hosts.includes(req.url)) {
    refuse(req.url)
    return near.end('HTTP/1.1 403 Forbidden\r\n\r\n')
  }
  const at = req.url.lastIndexOf(':')
  const far = connect(Number(req.url.slice(at + 1)), req.url.slice(0, at), () => {
    near.write('HTTP/1.1 200 Connection established\r\n\r\n')
    far.write(head)
    far.pipe(near).pipe(far)
  })
  far.on('error', () => near.destroy())
  near.on('error', () => far.destroy())
})
server.listen(3128, () => console.log('open'))
