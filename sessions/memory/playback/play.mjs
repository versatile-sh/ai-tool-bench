// Plays an earlier session again: the real client gets the same requests, a server in the same container gives the recorded
// answers, and the client runs the same commands. again.mjs gives it what each of them printed on that day.
// Of an output that was too large for it, the client keeps only the start in its recording and the whole text in a file.
// It ends well only when every answer was used and every result is the same.
//
//   node play.mjs <folder with the recording> <command that starts the client>...
import { spawn } from 'node:child_process'
import { readdirSync, readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { homedir } from 'node:os'
import { basename, join } from 'node:path'

export function read (text) {
  const turns = new Map()
  const asks = []
  const results = new Map()
  const printed = new Map()
  const aside = new Map()
  for (const line of text.split('\n').filter(Boolean)) {
    const { type, message, isSidechain, isMeta, toolUseResult } = JSON.parse(line)
    if (isSidechain || isMeta || !message) continue
    const blocks = typeof message.content === 'string' ? [{ type: 'text', text: message.content }] : message.content
    if (type === 'assistant') {
      const turn = turns.get(message.id) ?? { blocks: [] }
      turn.blocks.push(...blocks.filter((b) => b.type === 'text' || b.type === 'tool_use'))
      turns.set(message.id, turn)
    }
    if (type !== 'user') continue
    for (const b of blocks.filter((b) => b.type === 'tool_result')) {
      results.set(b.tool_use_id, plain(b.content))
      printed.set(b.tool_use_id, toolUseResult?.stdout ?? failed(plain(b.content)))
      if (toolUseResult?.persistedOutputPath) aside.set(b.tool_use_id, basename(toolUseResult.persistedOutputPath))
    }
    const said = blocks.filter((b) => b.type === 'text').map((b) => b.text).join('\n')
    if (said && !blocks.some((b) => b.type === 'tool_result')) asks.push(said)
  }
  return { asks, turns: [...turns.values()], results, printed, aside }
}

export function recorded (folder) {
  const files = readdirSync(folder).filter((name) => name.endsWith('.jsonl'))
  if (files.length !== 1) throw new Error(`${folder} has ${files.length} sessions`)
  const old = read(readFileSync(join(folder, files[0]), 'utf8'))
  for (const [id, name] of old.aside) old.printed.set(id, readFileSync(join(folder, basename(files[0], '.jsonl'), 'tool-results', name), 'utf8'))
  return old
}

function plain (content) {
  return typeof content === 'string' ? content : (content ?? []).map((b) => b.text ?? `[${b.type}]`).join('\n')
}

// The client puts two lines of its own around what a failed command printed: its exit code, and where it goes on.
function failed (text) {
  return text.replace(/^Exit code \d+\n?/, '').replace(/\n?Shell cwd was reset to \S+$/, '')
}

// The client writes a command into a longer script, with quotes of its own. This is what stays the same.
export function bare (text) {
  return text.replace(/<\s*\/dev\/null|["'\\\s]/g, '')
}

// Times, sizes, process numbers and names made by chance change from run to run, and so does the order of lines when several
// things run at once. So each of them counts as the same as another one, and lines are compared without their order.
export function alike (text) {
  const days = /\b(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec|Mon|Tue|Wed|Thu|Fri|Sat|Sun)\b/g
  const chance = /\b(?=[0-9a-f-]*\d)[0-9a-f]{7,}(-[0-9a-f]{4,})*\b/g
  return text.replace(/(tool-results\/)[a-z0-9]+\.txt/g, '$1id.txt').replace(chance, 'id').replace(days, 'day').replace(/\d+(\.\d+)?/g, '0').replace(/[ \t]+/g, ' ').split('\n').sort().join('\n')
}

export function differences (old, now) {
  const out = []
  for (const [id, text] of old) {
    if (!now.has(id)) out.push(`${id} has no result`)
    else if (alike(now.get(id)) !== alike(text)) out.push(`${id} was\n${text}\nand is now\n${now.get(id)}`)
  }
  return out
}

function answer (res, id, model, blocks) {
  res.writeHead(200, { 'content-type': 'text/event-stream' })
  const send = (type, fields) => res.write(`event: ${type}\ndata: ${JSON.stringify({ type, ...fields })}\n\n`)
  const usage = { input_tokens: 1, cache_read_input_tokens: 0, cache_creation_input_tokens: 0 }
  send('message_start', { message: { id, type: 'message', role: 'assistant', model, content: [], stop_reason: null, stop_sequence: null, usage: { ...usage, output_tokens: 1 } } })
  blocks.forEach((b, index) => {
    const tool = b.type === 'tool_use'
    send('content_block_start', { index, content_block: tool ? { type: b.type, id: b.id, name: b.name, input: {} } : { type: 'text', text: '' } })
    send('content_block_delta', { index, delta: tool ? { type: 'input_json_delta', partial_json: JSON.stringify(b.input) } : { type: 'text_delta', text: b.text } })
    send('content_block_stop', { index })
  })
  send('message_delta', { delta: { stop_reason: blocks.some((b) => b.type === 'tool_use') ? 'tool_use' : 'end_turn', stop_sequence: null }, usage: { ...usage, output_tokens: 1 } })
  send('message_stop', {})
  res.end()
}

// What a command of the last answer printed on that day: of the longest one in this script that did not run yet.
function find ({ turns, printed }, turn, ran, script) {
  const inside = (turns[turn]?.blocks ?? []).filter((b) => b.name === 'Bash' && !ran.has(b.id) && bare(script).includes(bare(b.input.command)))
  const call = inside.sort((a, b) => b.input.command.length - a.input.command.length)[0]
  if (call) ran.add(call.id)
  return printed.get(call?.id)
}

async function serve (old, used, ran) {
  const { turns } = old
  const server = createServer(async (req, res) => {
    if (req.url === '/printed') {
      const text = find(old, Math.max(...used), ran, Buffer.concat(await req.toArray()).toString())
      return res.writeHead(text === undefined ? 404 : 200).end(text)
    }
    const body = JSON.parse(Buffer.concat(await req.toArray()).toString() || '{}')
    if (req.method !== 'POST' || !req.url.startsWith('/v1/messages') || req.url.includes('count_tokens')) return res.writeHead(404).end('{}')
    if (!body.tools?.length) return answer(res, 'msg_small', body.model, [{ type: 'text', text: 'ok' }])
    const n = body.messages.filter((m) => m.role === 'assistant').length
    used.add(n)
    answer(res, `msg_played_${n}`, body.model, turns[n]?.blocks ?? [{ type: 'text', text: 'The recording has no more answers.' }])
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  return server
}

async function play (folder, client, args) {
  const old = recorded(folder)
  const used = new Set()
  const ran = new Set()
  const server = await serve(old, used, ran)
  const address = `http://127.0.0.1:${server.address().port}`
  const env = { ...process.env, ANTHROPIC_BASE_URL: address, ANTHROPIC_API_KEY: 'none', PLAYED_FROM: address, CLAUDE_CODE_SHELL_PREFIX: join(import.meta.dirname, 'again.mjs') }
  const child = spawn(client, args, { env, stdio: ['pipe', 'pipe', 'inherit'] })
  const waiting = [...old.asks]
  const next = () => waiting.length > 0
    ? child.stdin.write(`${JSON.stringify({ type: 'user', message: { role: 'user', content: waiting.shift() } })}\n`)
    : child.stdin.end()
  let rest = ''
  let session = ''
  const bad = []
  child.stdout.setEncoding('utf8').on('data', (text) => {
    const lines = (rest + text).split('\n')
    rest = lines.pop()
    for (const line of lines.filter(Boolean).map((one) => JSON.parse(one))) {
      session = line.session_id ?? session
      if (line.type !== 'result') continue
      if (line.is_error) bad.push(`the client ended a request with ${line.subtype}: ${line.result}`)
      next()
    }
  })
  next()
  const code = await new Promise((resolve) => child.on('close', resolve))
  server.close()
  const projects = join(homedir(), '.claude', 'projects')
  const saved = readdirSync(projects, { recursive: true }).find((name) => name.endsWith(`${session}.jsonl`))
  const again = read(readFileSync(join(projects, saved), 'utf8'))
  if (code !== 0) bad.push(`the client ended with ${code}`)
  if (used.size !== old.turns.length) bad.push(`${used.size} of ${old.turns.length} answers were used`)
  bad.push(...differences(old.results, again.results))
  for (const text of bad) console.log(text)
  console.log(`played ${old.asks.length} requests, ${old.turns.length} answers and ${old.results.size} results of tools, ${ran.size} of them as printed on that day`)
  return bad.length > 0 ? 1 : 0
}

if (import.meta.filename === process.argv[1]) process.exit(await play(process.argv[2], process.argv[3], process.argv.slice(4)))
