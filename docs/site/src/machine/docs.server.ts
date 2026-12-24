import { linkTo } from '../data/proof.server.ts'
import { dataVersion, documentNames, readDocument } from '../data/store.server.ts'
import { suites } from '../suites.ts'
import { DOCS } from './address.ts'

/** A document of the method as this site gives it to programs. */
export type Document = { name: string; title: string; about: string; text: string }

/** The page with measurements of other people; this site shows only its own. */
const OF_OTHERS = 'INDEPENDENT.md'

const CODE = /^(`{3,}|~{3,})[^\n]*\n[\s\S]*?^\1[ \t]*$|(`+)[^`\n]+\2(?!`)/gm
const LINK = /(\[(?:`[^`\n]*`|[^\]`])*\]\()([^()\s]+)((?:\s+"(?:\\.|[^"\\\n])*")?\))/g
const NOTE = /^[ \t]*<!--[\s\S]*?-->[ \t]*\n?|<!--[\s\S]*?-->/gm

/** A link to another document stays on this site; one to any other file of the repository leads to that file. */
function target(href: string, served: Set<string>): string {
  if (/^(?:[a-z][a-z+.-]*:|#|\/)/i.test(href)) return href
  const [path = '', anchor] = href.split('#')
  const file = new URL(path, 'file:///docs/').pathname.slice(1)
  const hash = anchor === undefined ? '' : `#${anchor}`
  if (served.has(file.replace(/^docs\//, ''))) return `${file.replace(/^docs\//, '')}${hash}`
  const [suite] = suites
  return suite ? `${linkTo(suite, file.replace(/\/$/, '')).url}${hash}` : href
}

/** The text without the notes for programs and with links that lead somewhere from here. Code stays as it is. */
function given(text: string, served: Set<string>): string {
  const linked = text.replace(LINK, (_, before: string, href: string, after: string) =>
    [before, target(href, served), after].join(''),
  )
  let at = 0
  const parts: string[] = []
  for (const code of linked.matchAll(CODE)) {
    parts.push(linked.slice(at, code.index).replace(NOTE, ''), code[0])
    at = code.index + code[0].length
  }
  return parts.concat(linked.slice(at).replace(NOTE, '')).join('')
}

const plain = (text: string): string =>
  text
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[*`]/g, '')
    .replace(/\s+/g, ' ')
    .trim()

/** The first sentence below the title, with the next ones while it is too short to say much. */
function aboutOf(text: string): string {
  const paragraph = text.split(/\n{2,}/).find((part) => !/^(?:#|\||<|```|\s*$)/.test(part)) ?? ''
  return /^.{40,}?[.?!](?=\s|$)/.exec(plain(paragraph))?.[0] ?? plain(paragraph)
}

function read(): Document[] {
  const texts = documentNames().flatMap((name): [string, string][] => {
    const text = name === OF_OTHERS ? undefined : readDocument(`docs/${name}`)
    return text === undefined || text.includes(OF_OTHERS) ? [] : [[name, text]]
  })
  const served = new Set(texts.map(([name]) => name))
  return texts.map(([name, text]) => {
    const own = given(text, served)
    return { name, title: plain(/^# (.+)$/m.exec(own)?.[1] ?? name), about: aboutOf(own), text: own }
  })
}

let known: { version: string; all: Document[] } | undefined

/** The documents that say how every number is made, as they stand in the repository. */
export function documents(): Document[] {
  const version = dataVersion()
  if (known?.version !== version) known = { version, all: read() }
  return known.all
}

export const documentPath = (name: string): string => `${DOCS}/${name}`
