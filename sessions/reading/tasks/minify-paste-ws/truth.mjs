import { createRequire } from 'node:module'
const WebSocket = createRequire('/work/repo/')('/work/repo')
const server = new WebSocket.Server({ port: 0, host: '127.0.0.1' }, () => {
  const client = new WebSocket(`ws://127.0.0.1:${server.address().port}`)
  client.on('open', () => { console.log(client._receiver._maxPayload); process.exit(0) })
})
