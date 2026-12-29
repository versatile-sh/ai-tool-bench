import { suiteById, type Suite } from '../suites.ts'
import { findFacts, lostIn, segments, toLines, type Fact, type Segment } from './facts.ts'
import type { Case, Item, TextRef } from './model.ts'
import type { Words } from './status.ts'
import { readEvidence, suiteData } from './store.server.ts'
import { findTool } from './tool.server.ts'
import { mainMetric } from './tools.ts'
import { kindOf } from './verdict.ts'

/** Texts longer than this are fetched by the page after it loads and drawn a screen at a time. */
export const LARGE = 60_000
const PREVIEW_LINES = 120
const CUT = /\[ai-tool-bench: the published copy stops here[^\]]*\]/

export type Side = {
  arm: string
  command?: string
  value?: number
  facts?: number
  characters?: number
  cut: boolean
  text?: Segment[]
  preview?: Segment[]
  /** Set when the text was measured and is not published. */
  withheld?: Withheld
}

export type Withheld = { why: Words; reason: Words; command: string; folder: string }

const WHY: Record<string, string> = {
  'holds the e-mail address of a person': 'tem o e-mail de uma pessoa',
  'comes from a project without a permissive licence': 'vem de um projeto sem licença permissiva',
}

function withheldOf(refs: TextRef[] | undefined, caseId: string): Withheld | undefined {
  const reason = refs?.find((ref) => ref.withheld)?.withheld
  if (!reason) return undefined
  const said = { en: reason, 'pt-br': WHY[reason] ?? 'tem algo que não pode ser publicado' }
  return {
    why: {
      en: `This text ${said.en}, so it is not published.`,
      'pt-br': `Este texto ${said['pt-br']}, então não é publicado.`,
    },
    reason: said,
    command: `go run ./cmd/aibench run ${caseId}`,
    folder: `.cache/withheld/${caseId}/`,
  }
}

export type ItemView = {
  suite: string
  tool: string
  caseId: string
  caseTitle: string
  id: string
  slug: string
  title?: string
  metric?: string
  metricKind: ReturnType<typeof kindOf>
  wanted?: number
  highlighted: boolean
  baseline: Side
  arms: (Side & { hidden: string[]; hiddenCount?: number })[]
  previous?: { slug: string; label: string }
  next?: { slug: string; label: string }
}

type Loaded = { suite: Suite; entry: Case; item: Item; index: number; list: Item[] }

const linkTo = (other: Item | undefined) =>
  other ? { slug: other.slug, label: other.title ?? other.id } : undefined

function locate(suiteId?: string, toolId?: string, caseId?: string, slug?: string): Loaded | undefined {
  const suite = suiteById(suiteId)
  const entry = findTool(suiteId, toolId)?.cases.find((candidate) => candidate.id === caseId)
  if (!suite || !entry) return undefined
  const list = entry.items.filter((item) => Object.keys(item.texts).length > 0)
  const index = list.findIndex((item) => item.slug === slug)
  const item = list[index]
  return item ? { suite, entry, item, index, list } : undefined
}

const publishedText = ({ suite, entry, item }: Loaded, arm: string): string | undefined => {
  const parts = item.texts[arm]?.map((ref) =>
    ref.file === undefined ? undefined : readEvidence(suite, entry.id, ref.file),
  )
  if (!parts || parts.some((part) => part === undefined)) return undefined
  return parts.join('\n')
}

/** As the page draws it: an HTML parser would turn a carriage return or a null byte into something the client does not expect. */
const textOf = (loaded: Loaded, arm: string): string | undefined =>
  publishedText(loaded, arm)?.replace(/\r\n?/g, '\n').replaceAll('\0', '')

const countOf = (facts: Fact[], kind: string): number => facts.filter((fact) => fact.kind === kind).length

/** Whether our marks say the same as the published counts, kind by kind; if not, none is shown. */
function agrees({ facts }: Item, arm: string, wanted: Fact[], gone: Fact[]): boolean {
  if (!facts) return false
  const kinds = facts.kinds ?? { '': facts }
  return Object.entries(kinds).every(([kind, published]) => {
    const kept = published.arms[arm]
    return (
      kept !== undefined &&
      countOf(wanted, kind) === published.wanted &&
      countOf(gone, kind) === published.wanted - kept
    )
  })
}

function marked(loaded: Loaded): {
  baseline: string
  arms: string[]
  texts: Map<string, string>
  pieces?: Segment[]
  lost: Map<string, Fact[]>
} {
  const { suite, entry, item } = loaded
  const baseline =
    entry.arms.find((declared) => declared.role === 'baseline')?.name ?? entry.comparisons[0]?.against ?? ''
  const arms = entry.arms
    .map((declared) => declared.name)
    .filter((arm) => arm !== baseline && item.texts[arm])
  const texts = new Map(
    [baseline, ...arms].flatMap((arm): [string, string][] => {
      const text = textOf(loaded, arm)
      return text === undefined ? [] : [[arm, text]]
    }),
  )
  const patterns = suiteData(suite).facts.get(entry.id)?.get(item.id)
  const source = texts.get(baseline)
  if (!patterns || source === undefined) return { baseline, arms, texts, lost: new Map() }
  const wanted = findFacts(source, patterns)
  const lost = new Map(
    arms.flatMap((arm): [string, Fact[]][] => {
      const text = texts.get(arm)
      if (text === undefined) return []
      const gone = lostIn(wanted, text)
      return agrees(item, arm, wanted, gone) ? [[arm, gone]] : []
    }),
  )
  return { baseline, arms, texts, pieces: lost.size > 0 ? segments(source, lost) : undefined, lost }
}

function side(loaded: Loaded, arm: string, text: string | undefined, pieces?: Segment[]): Side {
  const { entry, item } = loaded
  const metric = mainMetric(entry)?.name
  const base: Side = {
    arm,
    command: item.commands[arm],
    value: metric ? item.metrics[metric]?.[arm] : undefined,
    facts: item.facts?.arms[arm],
    characters: item.texts[arm]?.reduce((sum, ref) => sum + (ref.characters ?? 0), 0),
    cut: text !== undefined && CUT.test(text),
    withheld: withheldOf(item.texts[arm], entry.id),
  }
  if (text === undefined) return base
  const all = pieces ?? [{ text }]
  if (text.length <= LARGE) return { ...base, text: all }
  return {
    ...base,
    preview: toLines(all)
      .slice(0, PREVIEW_LINES)
      .flatMap((line) => line.concat({ text: '\n' })),
  }
}

export function itemView(
  suiteId?: string,
  toolId?: string,
  caseId?: string,
  slug?: string,
): ItemView | undefined {
  const loaded = locate(suiteId, toolId, caseId, slug)
  if (!loaded) return undefined
  const { suite, entry, item, index, list } = loaded
  const { baseline, arms, texts, pieces, lost } = marked(loaded)
  const metric = mainMetric(entry)?.name
  return {
    suite: suite.id,
    tool: toolId ?? entry.tool,
    caseId: entry.id,
    caseTitle: entry.title,
    id: item.id,
    slug: item.slug,
    title: item.title,
    metric,
    metricKind: kindOf(metric ?? ''),
    wanted: item.facts?.wanted,
    highlighted: lost.size > 0,
    baseline: side(loaded, baseline, texts.get(baseline), pieces),
    arms: arms.map((arm) =>
      Object.assign(side(loaded, arm, texts.get(arm)), {
        hidden: [...new Set(lost.get(arm)?.map((fact) => fact.value))].slice(0, 12),
        hiddenCount:
          item.facts && item.facts.arms[arm] !== undefined
            ? item.facts.wanted - item.facts.arms[arm]
            : undefined,
      }),
    ),
    previous: linkTo(list[index - 1]),
    next: linkTo(list[index + 1]),
  }
}

/** The whole text of one side of one item, line by line, with lost facts marked on the baseline. */
export function itemLines(
  suiteId?: string,
  toolId?: string,
  caseId?: string,
  slug?: string,
  arm?: string,
): Segment[][] | undefined {
  const loaded = locate(suiteId, toolId, caseId, slug)
  if (!loaded || !arm) return undefined
  const { baseline, texts, pieces } = marked(loaded)
  const text = texts.get(arm)
  if (text === undefined) return undefined
  return toLines(arm === baseline && pieces ? pieces : [{ text }])
}

export function itemText(
  suiteId?: string,
  toolId?: string,
  caseId?: string,
  slug?: string,
  arm?: string,
): string | undefined {
  const loaded = locate(suiteId, toolId, caseId, slug)
  return loaded && arm ? publishedText(loaded, arm) : undefined
}

/** The facts that each side of one example no longer shows, for the sides where our count is the published one. */
export function lostFacts(
  suiteId?: string,
  toolId?: string,
  caseId?: string,
  slug?: string,
): Map<string, Fact[]> | undefined {
  const loaded = locate(suiteId, toolId, caseId, slug)
  return loaded && marked(loaded).lost
}
