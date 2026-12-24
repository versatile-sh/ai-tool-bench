import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import { dataRoot } from '../../../src/root.ts'

const MOST = 5

type Planned = {
  skill: string
  promise: string
  number: string
  job: string
  judge: string
  second: string
  sentence?: string | undefined
  unjudged?: string | undefined
}
type Collection = { id: string; author: string; url: string }

/** One skill as the plan describes it. */
export type Skill = {
  id: string
  name: string
  promise: string
  counts: string
  job: string
  judge: string
  second: string
  /** The plain sentence that stands against the skill. */
  sentence?: string | undefined
  unjudged?: string | undefined
}

export type Person = {
  id: string
  name: string
  short: string
  collection: string
  url: string
  skills: Skill[]
}

/** The name people use: poteto, for Lauren Tan (poteto). */
const shortName = (name: string): string => /\((.+)\)/.exec(name)?.[1] ?? name

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null

const text = (record: Record<string, unknown>, field: string): string | undefined => {
  const value = record[field]
  return typeof value === 'string' && value !== '' ? value : undefined
}

const records = (value: unknown): Record<string, unknown>[] =>
  Array.isArray(value) ? value.filter(isRecord) : []

function read(file: string): string | undefined {
  const path = join(dataRoot(), 'skills', file)
  return existsSync(path) ? readFileSync(path, 'utf8') : undefined
}

function planned(): Planned[] {
  const source = read('evals.toml')
  if (!source) return []
  return records(parse(source)['evals']).flatMap((entry) => {
    const [skill, promise, number, job, judge, second] = [
      'skill',
      'promise',
      'number',
      'case',
      'judge',
      'second',
    ].map((field) => text(entry, field))
    const [unjudged, sentence] = [text(entry, 'not_judged'), text(entry, 'sentence')]
    return skill && promise && number && job && judge && second
      ? [{ skill, promise, number, job, judge, second, sentence, unjudged }]
      : []
  })
}

function collections(): Collection[] {
  const source = read('catalogue.json')
  if (!source) return []
  const catalogue: unknown = JSON.parse(source)
  return records(isRecord(catalogue) ? catalogue['collections'] : []).flatMap((entry) => {
    const [id, author, url] = ['id', 'author', 'url'].map((field) => text(entry, field))
    return id && author && url ? [{ id, author, url }] : []
  })
}

/** The authors of the skills on the plan, each with the most installed ones, in the order of the plan. */
export function people(): Person[] {
  const plan = planned()
  return collections().flatMap(({ id, author, url }) => {
    const skills = plan
      .filter((entry) => entry.skill.startsWith(`${id}/`))
      .slice(0, MOST)
      .map(({ skill, number, promise, job, judge, second, sentence, unjudged }) => ({
        id: skill,
        name: skill.slice(id.length + 1),
        promise,
        counts: number,
        job,
        judge,
        second,
        sentence,
        unjudged,
      }))
    if (skills.length === 0) return []
    const short = shortName(author)
    return [
      {
        id: short.toLowerCase().replace(/\s+/g, '-'),
        name: author,
        short,
        collection: new URL(url).pathname.slice(1),
        url,
        skills,
      },
    ]
  })
}
