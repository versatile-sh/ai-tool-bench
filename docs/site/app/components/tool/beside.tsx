import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { duel } from '../../../src/data/duel.ts'
import { Icon } from '../bench.tsx'
import { kindOf, type Kind } from '../outcome.ts'
import { headlineOf } from '../score/words.ts'
import { vars } from '../../kit/vars.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import { toneOf, type Tone } from '../../../src/data/tone.ts'
import { useLanguage } from '../use-language.ts'
import type { Section, TestRow, ToolHead } from './data.server.ts'
import { CommandLine } from '../../kit/code.tsx'
import { entriesOf } from './entries.ts'
import { shortName } from './short-names.ts'

const SHORT: Record<Kind, [string, string]> = {
  saved: ['Saves', 'Economiza'],
  catch: ['With a catch', 'Com ressalva'],
  unproven: ['No clear difference', 'Sem diferença clara'],
  more: ['Uses more', 'Gasta mais'],
}

/** Why a row has the colour it has, in two or three words. */
export function reasonOf(answer: Answer): [string, string] {
  const { tone, catch: caught, lossy } = toneOf(answer)
  if (tone === 'good') return caught ? SHORT.catch : SHORT.saved
  if (lossy) return SHORT.catch
  if (tone !== 'bad') {
    const said = headlineOf(answer)
    return [said.en, said['pt-br']]
  }
  return answer.spoiled || answer.fewer ? ['Loses something', 'Perde algo'] : SHORT.more
}

const PANE = 'test'

/** Shows the start of the opened test when the reader had scrolled past it. */
function showStart() {
  const pane = document.getElementById(PANE)
  if (pane && pane.getBoundingClientRect().top < 0) pane.scrollIntoView({ block: 'start' })
}

/** The change and its colour as the answer of the test has them, or as its two main numbers do. */
export function changeOf(row: TestRow, language: LanguageId): { change: number; tone?: Tone } | undefined {
  if (row.word) return undefined
  if (row.answer) return { change: row.answer.change, tone: toneOf(row.answer).tone }
  const metric = row.line?.measures[row.deciding]
  if (row.before === undefined || !metric) return undefined
  const pair = duel(
    language,
    { metric: metric.metric, better: 'lower' },
    [row.before, metric.value],
    metric.verdict,
  )
  return {
    change: 100 * (metric.value / (row.before || 1) - 1),
    tone: pair.chance || pair.small ? 'even' : pair.marks[1] === 'worse' ? 'bad' : 'good',
  }
}

function Change({ row }: { row: TestRow }) {
  const { language } = useLanguage()
  const shown = changeOf(row, language)
  if (!shown) return null
  const text = new Intl.NumberFormat(language === 'en' ? 'en' : 'pt-BR', {
    maximumFractionDigits: Math.abs(shown.change) < 10 ? 1 : 0,
    signDisplay: 'exceptZero',
  }).format(shown.change)
  return <b data-tone={row.unused ? undefined : shown.tone}>{text}%</b>
}

/** One test of the list: its name, its change and, for a screen reader and as a title, why it has its colour. */
function Row({ row, to, opened }: { row: TestRow; to: string; opened: boolean }) {
  const { t, language } = useLanguage()
  const why = row.word
    ? row.word[language]
    : row.unused
      ? t('Never used', 'Nunca usado')
      : t(...(row.answer ? reasonOf(row.answer) : SHORT[kindOf(row.line, row.deciding)]))
  return (
    <li>
      <Link
        to={to}
        aria-current={opened ? 'page' : undefined}
        title={`${row.name[language]}. ${why}.`}
        preventScrollReset
        prefetch="intent"
        viewTransition
        onClick={showStart}
      >
        <span className="t-name">{shortName(row)[language]}</span>
        {row.word ? <b>{row.word[language]}</b> : <Change row={row} />}
        {!row.word && <span className="p-hidden">, {why}</span>}
      </Link>
    </li>
  )
}

/** The tests of single commands as one entry of the list, with the commands under it. */
function Together({ rows, home, opened }: { rows: TestRow[]; home: string; opened: string }) {
  const { t } = useLanguage()
  if (rows.length === 0) return null
  return (
    <li className="t-together">
      <span className="t-name">{t('Command by command', 'Comando por comando')}</span>
      <ul>
        {rows.map((row) => (
          <li key={row.id}>
            <Link
              to={`${home}/${row.id}`}
              aria-current={row.id === opened ? 'page' : undefined}
              preventScrollReset
              prefetch="intent"
              viewTransition
              onClick={showStart}
            >
              {row.command && <CommandLine of={row.command} prompt={false} />}
              <Change row={row} />
            </Link>
          </li>
        ))}
      </ul>
    </li>
  )
}

/** The tests of a tool as a list, and one of them beside it. On a phone one of the two is on the screen. */
export function Beside({
  head,
  section: tab,
  opened,
  children,
}: {
  head: ToolHead
  section: 'tests' | 'proof'
  opened: string
  children: ReactNode
}) {
  const { t, path } = useLanguage()
  const { test: named } = useParams()
  const home = path(`/${head.suite}/${head.tool}/${tab}`)
  const sections: [Section, string][] = [
    ['jobs', t('Whole jobs', 'Tarefas inteiras')],
    ['pieces', t('Single steps', 'Uma etapa só')],
  ]
  const commands = head.tests.filter((row) => row.command).length
  const height = `${2.5 * entriesOf(head.tests) + 2.25 * commands + 5}rem`
  if (head.tests.length === 1) return <div id={PANE}>{children}</div>
  return (
    <div className="t-tests" data-open={named ? 'test' : 'list'} style={vars({ '--list': height })}>
      <nav aria-label={t('Tests', 'Testes')}>
        {sections.map(([section, title]) => {
          const rows = head.tests.filter((row) => row.section === section)
          return (
            rows.length > 0 && (
              <section key={section}>
                <h2>{title}</h2>
                <ul>
                  {rows
                    .filter((row) => !row.command)
                    .map((row) => (
                      <Row key={row.id} row={row} to={`${home}/${row.id}`} opened={row.id === opened} />
                    ))}
                  <Together rows={rows.filter((row) => row.command)} home={home} opened={opened} />
                </ul>
              </section>
            )
          )
        })}
      </nav>
      <div id={PANE}>
        <Link className="t-all" to={home} viewTransition>
          <Icon name="back" />
          {t('All tests', 'Todos os testes')}
        </Link>
        {children}
      </div>
    </div>
  )
}
