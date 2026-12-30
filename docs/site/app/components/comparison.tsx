import { COUNTED, FIRST_CHECK } from '../../src/data/answers.ts'
import { duel, shareDuel, type Duel } from '../../src/data/duel.ts'
import { METRIC_COLUMNS, type LedgerSide, type Line } from '../../src/data/ledger.ts'
import { MEASURES } from '../../src/data/measures.ts'
import type { Test } from '../../src/data/report.server.ts'
import { int } from '../../src/format.ts'
import { Roll } from './roll.tsx'
import { NO_SIDE } from './score/words.ts'
import { SideTable, type Column } from './side-table.tsx'
import { sideName } from './sides.ts'
import { useLanguage } from './use-language.ts'
import { Gap, Value } from './value.tsx'

type Words = ReturnType<typeof useLanguage>

const PLAIN: Record<string, Record<Words['language'], string>> = {
  'output tokens': { en: 'Tokens written', 'pt-br': 'Tokens escritos' },
  'input tokens': { en: 'Tokens read', 'pt-br': 'Tokens lidos' },
}

/** The name of a measure in everyday words, with its unit when the name does not say it. */
export function measureName(metric: string, language: Words['language']): string {
  const plain = PLAIN[metric]
  if (plain) return plain[language]
  const words = MEASURES[metric]
  const name = words?.name[language] ?? metric
  return words?.unit === 'tokens' && !/tokens/i.test(name) ? `${name} (tokens)` : name
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** What the second check of the same jobs counted, as it stands above its numbers. */
export const secondName = (name: string, { t, copy, language }: Words): string =>
  name === 'unmentioned bad input handled'
    ? t('Bad input handled', 'Dados inválidos tratados')
    : capital(copy.ledger.seconds[name] ?? COUNTED[name]?.[language] ?? name)

function columnOf(title: string, note: string | undefined, pair: Duel, parts: number[]): Column {
  return {
    title,
    note,
    open: pair.chance && pair.marks[1] !== 'equal',
    cells: ([0, 1] as const).map((index) => (
      <span className="figure" key={index}>
        <Value duel={pair} index={index} />
        <Roll share={(parts[index] ?? 0) / 100} clay={index === 0 ? 'block' : 'pigment'} />
        <Gap duel={pair} index={index} noted />
      </span>
    )),
  }
}

type Compared = Pick<Test, 'base' | 'brief' | 'tool' | 'unit'>

function columnsOf(test: Compared, before: Line, after: Line, words: Words): Column[] {
  const { t, language } = words
  const steps = after.second?.name === FIRST_CHECK
  const shares = [
    before.quality && after.quality
      ? columnOf(
          test.brief.check?.[language] ?? t('Success rate', 'Taxa de sucesso'),
          steps ? t('read by two AIs too', 'lidas também por duas IAs') : undefined,
          shareDuel(language, [before.quality.pct, after.quality.pct], after.quality.verdict),
          [before.quality.pct, after.quality.pct],
        )
      : undefined,
    before.second && after.second
      ? columnOf(
          secondName(after.second.name, words),
          steps ? t('the program alone', 'só o programa') : undefined,
          shareDuel(language, [before.second.pct, after.second.pct], after.second.verdict),
          [before.second.pct, after.second.pct],
        )
      : undefined,
  ].filter((column) => column !== undefined)
  const measures = METRIC_COLUMNS.toSorted((a, b) => Number(a === 'steps') - Number(b === 'steps')).flatMap(
    (name) => {
      const [first, second] = [before.measures[name], after.measures[name]]
      if (!first || !second) return []
      const top = Math.max(first.value, second.value) || 1
      return [
        columnOf(
          measureName(second.metric, language),
          `${t('mean', 'média')} ${test.unit[language]}`,
          duel(
            language,
            { metric: second.metric, better: 'lower' },
            [first.value, second.value],
            second.verdict,
          ),
          [(100 * first.value) / top, (100 * second.value) / top],
        ),
      ]
    },
  )
  return shares.concat(measures).slice(0, 4)
}

/** What a set of jobs is, when a test has a checked and an unchecked one. */
export function partNote(line: Line, { t, language }: Words): string | undefined {
  const n = int(language, line.items)
  if (!line.part) return undefined
  return line.part === 'checked'
    ? t(
        `${n} tasks with a hidden test. A program ran the finished code.`,
        `${n} tarefas com teste oculto. Um programa rodou o código pronto.`,
      )
    : t(
        `The other ${n} tasks. A model judged them without knowing the side. Nobody ran the code.`,
        `As outras ${n} tarefas. Um modelo avaliou sem saber de que lado vinham. Ninguém rodou o código.`,
      )
}

/** One side against the reference: a table for each set of jobs. */
export function Comparison({ test, side }: { test: Compared; side: LedgerSide }) {
  const words = useLanguage()
  const names = [test.base, side].map((entry) => sideName(entry, test.tool, words))
  return side.lines.map((line, part) => {
    const before = test.base.lines[part]
    const note = partNote(line, words)
    if (!before) return null
    const columns = columnsOf(test, before, line, words)
    return (
      <div className="comparison" key={line.part ?? side.arm}>
        {note && <p className="part-note">{note}</p>}
        <SideTable sides={names} columns={columns} />
        {columns.some(({ open }) => open) && <p className="part-note">{NO_SIDE[words.language]}</p>}
      </div>
    )
  })
}
