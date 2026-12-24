import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse as parseToml } from 'smol-toml'
import { dataRoot } from '../root.ts'
import { isRecord, stampedJson } from './stamped.server.ts'

/** One way a person asked for a job, word for word as the agent received it. */
export type Wording = { id: string; style: string; text: string }

export const REQUESTS = 'sessions/tasks'

const SAFE_NAME = /^[\w][\w-]*$/

const isWording = (value: unknown): value is Wording =>
  typeof value === 'object' &&
  value !== null &&
  'id' in value &&
  'style' in value &&
  'text' in value &&
  [value.id, value.style, value.text].every((field) => typeof field === 'string')

function sentIn(task: unknown): Wording[] {
  if (!isRecord(task)) return []
  const { requests, prompt } = task
  const list = Array.isArray(requests) ? requests.filter(isWording) : []
  if (list.length > 0 || typeof prompt !== 'string' || !prompt.trim()) return list
  return [{ id: '1', style: '', text: prompt }]
}

/** What the recording of a test says it sent, job by job. */
const recording = stampedJson((file) => {
  const tasks = isRecord(file) && isRecord(file['tasks']) ? file['tasks'] : {}
  return new Map(Object.entries(tasks).map(([job, task]) => [job, sentIn(task)]))
})

/** The wordings of a job: those the recording of the test sent, else those of its file; none without either. */
export function wordingsOf(job: string, test: string): Wording[] {
  const sent = SAFE_NAME.test(test)
    ? recording(join(dataRoot(), 'cases', test, 'recording.json'))?.get(job)
    : undefined
  if (sent?.length) return sent
  const path = join(dataRoot(), REQUESTS, job, 'requests.toml')
  if (!SAFE_NAME.test(job) || !existsSync(path)) return []
  try {
    const file = parseToml(readFileSync(path, 'utf8')) as { request?: unknown }
    return Array.isArray(file.request) ? file.request.filter(isWording) : []
  } catch (error) {
    console.warn(`bench: ${path} could not be read: ${String(error)}`)
    return []
  }
}
