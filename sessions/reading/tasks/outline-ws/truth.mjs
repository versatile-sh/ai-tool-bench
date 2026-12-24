import { createRequire } from 'node:module'

const WebSocket = createRequire(import.meta.url)('/work/repo/index.js')
const socket = new WebSocket('ws://127.0.0.1:9')
socket.on('error', () => {})
console.log(socket._maxPendingAutoPongs)
