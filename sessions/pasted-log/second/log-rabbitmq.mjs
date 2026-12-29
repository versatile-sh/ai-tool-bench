// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/rabbitmq-log')
const unit = ' ms'
console.log(`${line('Time to start RabbitMQ').trim().split(' ').at(-2)}${unit}`)
