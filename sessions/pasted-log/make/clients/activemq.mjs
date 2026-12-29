import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const stomp = (user, pass, ...frames) => raw(61613, [`CONNECT\naccept-version:1.2\nlogin:${user}\npasscode:${pass}\n\n\0`, ...frames], 500)
await up(8161)
for (let i = 0; i < 6; i++) { await stomp('admin', pick(['admin', 'guess']), `SEND\ndestination:/queue/orders\n\n${id()}\0`); await pause(300, 1900) }
await raw(61613, ['HELLO\n\n\0'])
await pause(300, 1200)
await raw(61616, ['GET / HTTP/1.1\r\n\r\n'])
await raw(5672, ['GET / HTTP/1.1\r\n\r\n'])
await pause(500, 2500)
await raw(1883, [Buffer.from([16, 4, 1, 2, 3, 4])])
await raw(61616, [Buffer.from([127, 255, 255, 255, 1])])
