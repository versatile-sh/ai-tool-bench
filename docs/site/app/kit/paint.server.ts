import type { Segment } from '../../src/data/facts.ts'
import { LOST, PLAIN, type Painted } from './painted.ts'

export type Language =
  | 'shell'
  | 'git'
  | 'grep'
  | 'tests'
  | 'python'
  | 'javascript'
  | 'json'
  | 'data'
  | 'html'
  | 'markdown'
  | 'text'

/** Longer texts are not coloured: the colour would weigh more than it helps. Lost parts stay marked at any length. */
export const COLOUR_LIMIT = 24_000

type Kind = 'p' | 'f' | 'a' | 'l' | 's' | 'n' | 'c' | 'k' | 'o' | 'i' | 'd'

type Rule = [pattern: string, kind: Kind]

const grammar = (rules: Rule[]) => ({
  expression: new RegExp(rules.map(([pattern]) => `(${pattern})`).join('|'), 'gm'),
  kinds: rules.map(([, kind]) => kind),
})

const DOUBLE = String.raw`"(?:[^"\\\n]|\\.)*"`
const SINGLE = String.raw`'(?:[^'\\\n]|\\.)*'`
const NUMBER = String.raw`(?<![\w.])-?\d+(?:\.\d+)*%?(?![A-Za-z_\d])`
const EXTENSIONS =
  'py|pyi|ts|tsx|js|jsx|mjs|cjs|json|jsonl|md|rst|toml|yml|yaml|txt|html|css|go|rs|cfg|ini|lock|sh|svg|png|typed|csv'
const PATH = String.raw`(?<![\w/.{}*-])(?:(?:\.{0,2}/|~/)?(?:[\w.{}@*-]+/)+[\w.{}@*-]*|[\w{}*-][\w.{}*-]*\.(?:${EXTENSIONS})(?![\w-]))`

const listing: Rule[] = [
  [String.raw`^[^\s:'"()]+(?=:\d+[:-])`, 'a'],
  [String.raw`(?<=^[^\s:'"()]+:)\d+(?=[:-])`, 'l'],
  [String.raw`^ *\d+(?=[:\t])`, 'l'],
  [PATH, 'a'],
]

const code = (comment: string, strings: string, keywords: string): Rule[] => [
  [comment, 'c'],
  [strings, 's'],
  [String.raw`(?<![\w.])(?:${keywords})(?![\w])`, 'k'],
  [NUMBER, 'n'],
]

const grammars = {
  shell: grammar([
    [String.raw`(?<=^|\s)#.*$`, 'c'],
    [`${DOUBLE}|${SINGLE}`, 's'],
    [String.raw`\$\{\w+\}|\$\w+|(?<![\w$])\{[a-z_]+\}`, 'a'],
    [String.raw`\|\||&&|[|;<>]|>>|\$\(|\)`, 'o'],
    [String.raw`(?<=(?:^|[|;&]|\$\()[ \t]*)[A-Za-z_][\w.-]*(?![\w./=-])`, 'p'],
    [String.raw`(?<=\bgit[ \t]+)[a-z][a-z-]*`, 'p'],
    [String.raw`(?<=\s)--?[A-Za-z0-9][\w-]*=?`, 'f'],
    [PATH, 'a'],
    [NUMBER, 'n'],
  ]),
  git: grammar([
    [
      String.raw`^diff --git .*$|^index [0-9a-f].*$|^(?:new|deleted) file mode .*$|^similarity index .*$`,
      'c',
    ],
    [String.raw`^(?:---|\+\+\+) .*$`, 'a'],
    [String.raw`^@@[^@\n]*@@`, 'l'],
    [String.raw`^\d+(?:,\d+)?[acd]\d+(?:,\d+)?$`, 'l'],
    [String.raw`^\+.*$|^> .*$`, 'i'],
    [String.raw`^-(?!--$).*$|^< .*$`, 'd'],
    [
      String.raw`^commit(?= [0-9a-f]{7})|^(?:Author|AuthorDate|Commit|CommitDate|Date|Merge):|^[ \t]+(?:modified|new file|deleted|renamed|both modified):`,
      'k',
    ],
    [String.raw`(?<=^commit )[0-9a-f]{7,40}|^\^?[0-9a-f]{7,40}(?![\w/.])`, 'n'],
    [String.raw`\([^()\n]*\d{4}-\d\d-\d\d[^()\n]*\)`, 'c'],
    [String.raw`<[^<>\n@]+@[^<>\n]+>`, 's'],
    [String.raw`\(HEAD[^)\n]*\)`, 'f'],
    [String.raw`(?<=\| +\d+ \+*)-+(?=$)`, 'd'],
    [String.raw`(?<=\| +\d+ )\++`, 'i'],
    [PATH, 'a'],
    [NUMBER, 'n'],
  ]),
  grep: grammar([...listing, [`${DOUBLE}|${SINGLE}`, 's'], [NUMBER, 'n']]),
  tests: grammar([
    [String.raw`^=+.*=+$|^-+ .* -+$`, 'c'],
    [String.raw`^_+ .* _+$`, 'p'],
    [String.raw`^E(?=\s|$)|^>(?=\s)`, 'f'],
    [String.raw`(?<![\w.])(?:FAILED|PASSED|ERROR|XFAIL|XPASS|SKIPPED|FAILURES|ERRORS)(?![\w])`, 'k'],
    [String.raw`(?<![\w.])(?:[A-Z]\w*)?(?:Error|Exception|Warning|Failure|Exit|Interrupt)(?![\w])`, 'k'],
    [String.raw`::[\w\[\]-]+`, 'p'],
    [String.raw`(?<=\.(?:py|js|ts|go|rs):)\d+`, 'l'],
    [`${DOUBLE}|${SINGLE}`, 's'],
    [PATH, 'a'],
    [NUMBER, 'n'],
  ]),
  python: grammar([
    [String.raw`^[ \t]*@[\w.]+`, 'f'],
    [String.raw`(?<=\b(?:def|class)[ \t]+)\w+`, 'p'],
    ...code(
      '#.*$',
      String.raw`(?:(?<!\w)[rbfu]{1,2})?(?:"""[\s\S]*?"""|'''[\s\S]*?'''|${DOUBLE}|${SINGLE})`,
      'False|None|True|and|as|assert|async|await|break|class|continue|def|del|elif|else|except|finally|for|from|global|if|import|in|is|lambda|nonlocal|not|or|pass|raise|return|try|while|with|yield',
    ),
  ]),
  javascript: grammar([
    [String.raw`(?<=\b(?:function|class|func|fn|type|interface|struct)[ \t]+)\w+`, 'p'],
    ...code(
      String.raw`(?<![:\\])\/\/.*$|\/\*[\s\S]*?\*\/`,
      String.raw`${DOUBLE}|${SINGLE}|\x60(?:[^\x60\\]|\\[\s\S])*\x60`,
      'as|async|await|break|case|catch|chan|class|const|continue|default|defer|delete|do|else|enum|export|extends|false|finally|fn|for|from|func|function|go|if|impl|implements|import|in|instanceof|interface|let|match|mod|mut|new|nil|null|of|package|pub|range|return|select|self|static|struct|super|switch|this|throw|trait|true|try|type|typeof|undefined|use|var|void|while|yield',
    ),
  ]),
  json: grammar([
    [`${DOUBLE}(?=[ \\t]*:)`, 'k'],
    [DOUBLE, 's'],
    [String.raw`(?<![\w"])(?:true|false|null)(?![\w"])`, 'f'],
    [NUMBER, 'n'],
  ]),
  data: grammar([
    [
      String.raw`(?<=^[ \t]*(?:- )?)(?!- )[A-Za-z_][\w. -]*?(?=(?:\[[^\]\n]*\])?(?:\{[^}\n]*\})?:(?:[ \t]|$))`,
      'k',
    ],
    [String.raw`^[ \t]*#.*$`, 'c'],
    [String.raw`^\[{1,2}[A-Za-z_"][^\]\n]*\]{1,2}$`, 'k'],
    [String.raw`^[ \t]*[A-Za-z_][\w.-]*(?=[ \t]*=)`, 'k'],
    [String.raw`\{[^{}\n]*\}(?=:)`, 'f'],
    [`${DOUBLE}|${SINGLE}`, 's'],
    [String.raw`(?<![\w"])(?:true|false|null)(?![\w"])`, 'f'],
    [String.raw`(?<![\w.-])-?\d+(?:\.\d+)?(?![\w.-])`, 'n'],
  ]),
  html: grammar([
    [String.raw`<!--[\s\S]*?-->|<![^>\n]*>`, 'c'],
    [String.raw`<\/?[A-Za-z][\w:-]*|\/?>`, 'k'],
    [String.raw`(?<=\s)[A-Za-z_:][\w:.-]*(?==["'])`, 'f'],
    [String.raw`(?<==)(?:"[^"\n]*"|'[^'\n]*')`, 's'],
    [String.raw`&#?\w+;`, 'n'],
  ]),
  markdown: grammar([
    [String.raw`^#{1,6} .*$`, 'k'],
    [String.raw`^[ \t]*\x60{3}.*$|^>.*$`, 'c'],
    [String.raw`\x60[^\x60\n]+\x60`, 's'],
    [String.raw`(?<=\]\()[^)\s]+(?=\))|https?:\/\/[^\s)>\]]+`, 'a'],
    [String.raw`\*\*[^*\n]+\*\*`, 'p'],
    [String.raw`^[ \t]*(?:[-*+]|\d+\.)(?= )`, 'o'],
  ]),
}

function colour(text: string, language: Language, kinds: string[]) {
  if (language === 'text' || text.length > COLOUR_LIMIT) return
  const { expression, kinds: names } = grammars[language]
  for (const match of text.matchAll(expression)) {
    const group = match.findIndex((value, index) => index > 0 && value !== undefined)
    kinds.fill(names[group - 1] ?? PLAIN, match.index, match.index + match[0].length)
  }
}

const encode = (kinds: string[]): string => {
  let runs = ''
  for (let from = 0, at = 1; at <= kinds.length; at++) {
    if (at < kinds.length && kinds[at] === kinds[from]) continue
    runs += `${at - from}${kinds[from]}`
    from = at
  }
  return runs
}

const segmentsOf = (source: string | Segment[] | Segment[][]): Segment[] =>
  typeof source === 'string'
    ? [{ text: source }]
    : source.flatMap((entry, index) =>
        Array.isArray(entry) ? (index > 0 ? [{ text: '\n' }, ...entry] : entry) : [entry],
      )

/** Colours a text, given whole, as segments or as lines. With an arm, the parts that the arm lost are marked over the colours. */
export function paint(source: string | Segment[] | Segment[][], language: Language, arm?: string): Painted {
  const segments = segmentsOf(source)
  const text = segments.map((segment) => segment.text).join('')
  const kinds = Array.from<string>({ length: text.length }).fill(PLAIN)
  colour(text, language, kinds)
  let at = 0
  for (const segment of segments) {
    const end = at + segment.text.length
    if (arm !== undefined && segment.lost?.includes(arm)) kinds.fill(LOST, at, end)
    at = end
  }
  return { text, runs: encode(kinds) }
}

const BY_EXTENSION: [RegExp, Language][] = [
  [/\.(?:pyi?)$/, 'python'],
  [/\.(?:[cm]?[jt]sx?|go|rs|java|c|h|cpp|css)$/, 'javascript'],
  [/\.(?:json|jsonl)$/, 'json'],
  [/\.(?:ya?ml|toon|toml)$/, 'data'],
  [/\.(?:html?|svg|xml)$/, 'html'],
  [/\.(?:md|rst)$/, 'markdown'],
]

const BY_PROGRAM: [RegExp, Language][] = [
  [/\bgit\s+(?:-\S+\s+)*(?:diff|show|log|status|blame|branch|stash)\b|(?:^|[|;&]\s*)diff\s/, 'git'],
  [/\b(?:pytest|jest|vitest|go test|cargo test|npm test)\b/, 'tests'],
  [/(?:^|[|;&]\s*)(?:grep|rg|find|ls|wc|tree|du)\b/, 'grep'],
  [/(?:^|[|;&]\s*)jq\b/, 'json'],
]

/** The language of what a command printed, read from the command and from the name of the file it showed. */
export function languageFor(command: string, file = ''): Language {
  const program = BY_PROGRAM.find(([pattern]) => pattern.test(command))?.[1]
  if (program) return program
  const names = [file, ...command.split(/[\s'"]+/).toReversed()]
  for (const name of names) {
    const found = BY_EXTENSION.find(([pattern]) => pattern.test(name))?.[1]
    if (found) return found
  }
  return 'text'
}
