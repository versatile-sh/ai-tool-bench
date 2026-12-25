import { languages, type LanguageId } from '../languages.ts'
import { DATA, DOCS } from './address.ts'
import { bestFile } from './best.server.ts'
import { documents } from './docs.server.ts'
import { indexFile } from './index.server.ts'
import { layout } from './layout.ts'
import { llms, llmsFull } from './llms.server.ts'
import { full } from './origin.ts'
import { robots, sitemap } from './pages.server.ts'
import { schemaOf } from './schema.ts'
import { skillFile } from './skill-file.server.ts'
import { testFile } from './test.server.ts'
import { toolFile } from './tool.server.ts'

export type MachineFile = { type: string; body: string }

const PLAIN = 'text/plain; charset=utf-8'
const MARKDOWN = 'text/markdown; charset=utf-8'
const XML = 'application/xml; charset=utf-8'
const JSON_TYPE = 'application/json; charset=utf-8'

const json = (value: object | undefined, depth?: number): MachineFile | undefined =>
  value && { type: JSON_TYPE, body: `${layout(value, depth)}\n` }

const plain = (body: string): MachineFile => ({ type: PLAIN, body })

const TEXTS: Record<string, (language: LanguageId) => string> = {
  'llms.txt': llms,
  'llms-full.txt': llmsFull,
}

function textAt(path: string): MachineFile | undefined {
  for (const { id, prefix } of languages) {
    const write = path.startsWith(`${prefix}/`) ? TEXTS[path.slice(prefix.length + 1)] : undefined
    if (write) return plain(write(id))
  }
  return undefined
}

function dataAt(path: string): MachineFile | undefined {
  if (path === 'index.json') return json(indexFile(), 3)
  if (path === 'best.json') return json(bestFile(), 4)
  if (path === 'schema.json') return json(schemaOf(full(`${DATA}/schema.json`)), 4)
  const [, folder, name = '', test] =
    path.match(/^(tools|tests|skills)\/([\w-]+)(?:\/([\w-]+))?\.json$/) ?? []
  if (folder === 'tests') return test === undefined ? undefined : json(testFile(name, test), 2)
  if (test !== undefined) return undefined
  if (folder === 'tools') return json(toolFile(name), 3)
  return folder === 'skills' ? json(skillFile(name), 3) : undefined
}

function documentAt(name: string): MachineFile | undefined {
  const found = documents().find((document) => document.name === name)
  return found && { type: MARKDOWN, body: found.text }
}

/** The file for programs that stands at an address of this site; nothing when there is none. */
export function fileAt(path: string): MachineFile | undefined {
  if (path === '/robots.txt') return plain(robots())
  if (path === '/sitemap.xml') return { type: XML, body: sitemap() }
  if (path.startsWith(`${DATA}/`)) return dataAt(path.slice(DATA.length + 1))
  return path.startsWith(`${DOCS}/`) ? documentAt(path.slice(DOCS.length + 1)) : textAt(path)
}
