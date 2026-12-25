import type { Words } from '../../../src/data/status.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Line, Run } from '../before-after-pages.ts'

export type Call = { tool: string; call: string }

/** One recorded session, as the case publishes it. */
export type Side = {
  calls: Call[]
  answer: string
  diff?: string
  price_usd: number
  passed: boolean
  correct: boolean
}

export type Chosen = 'typical' | 'largest saving' | 'largest loss'

/** One job in its first comparable run, without and with the tool. */
export type Pair = {
  chosen_as: Chosen[]
  job: string
  change_pct: number
  run: number
  request: string
  without: Side
  with: Side
}

export type SessionsFile = { tools: { tool: string; pairs: Pair[] }[] }

/** What of a session shows what a tool did: how Claude answers, what it writes, or what it runs. */
export type Shows = 'answer' | 'change' | 'calls'

const SHOWN: Record<string, Shows> = { caveman: 'answer', ponytail: 'change' }

export const showsOf = (tool: string, pair: Pair): Shows => {
  const shows = SHOWN[tool] ?? 'calls'
  return shows === 'change' && !pair.without.diff && !pair.with.diff ? 'answer' : shows
}

export const rightIn = ({ passed, correct }: Side): boolean => passed && correct

const changed = (line: string): boolean => /^[+-](?![+-]{2} )/.test(line)

/** How much there is of what is shown: characters of the answer, changed lines, or calls. */
export function sizeOf(shows: Shows, side: Side): number {
  if (shows === 'calls') return side.calls.length
  if (shows === 'answer') return side.answer.length
  return (side.diff ?? '').split('\n').filter(changed).length
}

export const changeBetween = (without: number, own: number): number =>
  without === 0 ? (own === 0 ? 0 : 100) : 100 * (own / without - 1)

export const CHOSEN_WORDS: Record<Chosen, Words> = {
  typical: { en: 'typical', 'pt-br': 'típica' },
  'largest saving': { en: 'biggest saving', 'pt-br': 'maior economia' },
  'largest loss': { en: 'biggest loss', 'pt-br': 'maior perda' },
}

export const chosenLabel = (language: LanguageId, pair: Pair): string => {
  const words = pair.chosen_as.map((as) => CHOSEN_WORDS[as][language]).join(', ')
  return words.charAt(0).toUpperCase() + words.slice(1)
}

const line = (text: string, is?: Line['is']): Line => ({ runs: [{ text }], ...(is && { is }) })

/** A paragraph or a heading without the marks of Markdown; what stood between backticks is kept as code. */
function prose(text: string, is?: Line['is']): Line {
  const parts = text.replaceAll('**', '').split(/`([^`\n]+)`/)
  const runs = parts.flatMap((part, index): Run[] => {
    if (part === '') return []
    return [index % 2 === 1 ? { text: part, code: true } : { text: part }]
  })
  return { runs, ...(is && { is }) }
}

/** An answer as it reads: its paragraphs, its headings and its code, without the marks of Markdown. */
export function answerLines(answer: string): Line[] {
  const lines: Line[] = []
  let block: string[] = []
  let fenced = false
  const close = () => {
    if (block.length > 0) lines.push(prose(block.join('\n')))
    block = []
  }
  for (const text of answer.split('\n')) {
    if (/^\s*(?:```|~~~)/.test(text)) {
      close()
      fenced = !fenced
    } else if (fenced) lines.push(line(text, 'code'))
    else if (/^\s{0,3}#{1,6}\s/.test(text)) {
      close()
      lines.push(prose(text.replace(/^\s*#+\s+/, ''), 'head'))
    } else if (text.trim() === '') close()
    else block.push(text)
  }
  close()
  return lines
}

const ENDING: Words = { en: 'End of the answer', 'pt-br': 'Fim da resposta' }
const NOTHING: Words = { en: 'No code changed', 'pt-br': 'Nenhum código alterado' }

/** About how much of an answer is shown under the calls. */
export const END_CHARACTERS = 320

/** The last whole paragraphs of an answer, or the last sentences of one that is longer than that. */
export function endOf(answer: string): string {
  const paragraphs = answer.trim().split(/\n\s*\n/)
  let end = paragraphs.pop()!
  while (paragraphs.length > 0 && end.length + paragraphs.at(-1)!.length <= END_CHARACTERS)
    end = `${paragraphs.pop()!}\n\n${end}`
  if (end.length > END_CHARACTERS) {
    const tail = end.slice(-END_CHARACTERS)
    const sentence = tail.search(/(?<=[.!?:]\s)\S/)
    end = `\u2026 ${sentence < 0 ? tail.slice(tail.indexOf(' ') + 1) : tail.slice(sentence)}`
  }
  const fences = end.split('\n').filter((text) => /^\s*```/.test(text)).length
  return fences % 2 === 1 ? `\`\`\`\n${end}` : end
}

const isText = (file: string): number => (/\.(?:md|mdx|txt|rst)$/.test(file) ? 1 : 0)

/** A change to the code as lines: the name of each file and its changed places, with the code files first. */
export function diffLines(diff: string): Line[] {
  return diff
    .split(/^diff --git /m)
    .slice(1)
    .map((part) => {
      const [header = '', ...rest] = part.replace(/\n$/, '').split('\n')
      const file = header.slice(header.lastIndexOf(' b/') + 3)
      const from = rest.findIndex((text) => text.startsWith('@@'))
      const body = from < 0 ? [] : rest.slice(from)
      return { file, lines: body.map((text) => line(text.startsWith('@@') ? '\u2026' : text, 'code')) }
    })
    .toSorted((a, b) => isText(a.file) - isText(b.file))
    .flatMap(({ file, lines }) => [line(file, 'head')].concat(lines))
}

export const callLines = (calls: Call[]): Line[] =>
  calls.map(({ tool, call }) => line(tool === 'Bash' ? `$ ${call}` : `${tool} ${call}`, 'code'))

/** One side of a pair as it is drawn. */
export function sideLines(shows: Shows, side: Side, language: LanguageId): Line[] {
  if (shows === 'answer') return answerLines(side.answer)
  if (shows === 'change')
    return side.diff ? diffLines(side.diff) : [{ ...line(NOTHING[language]), lang: language }]
  const ending: Line = { ...line(ENDING[language], 'head'), lang: language }
  return [...callLines(side.calls), ending, ...answerLines(endOf(side.answer))]
}
