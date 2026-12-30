import { Link } from 'react-router'
import { amounts, duel, statOf, type Stat } from '../../../src/data/duel.ts'
import { percent } from '../../../src/format.ts'
import { METRICS } from '../../../src/data/scorecard.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { MetricColumn } from '../../../src/data/ledger.ts'
import { Facts } from '../../kit/page.tsx'
import { Panel } from '../../figures/panel.tsx'
import { Segmented } from '../../figures/segmented.tsx'
import { State } from '../../figures/state.tsx'
import { measureName } from '../comparison.tsx'
import { changeSaid, isOne } from '../score/jobs.tsx'
import { betweenOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { TestRow, ToolHead, ToolNumbers } from './data.server.ts'

type NumberRow = ToolNumbers[number]['rows'][number]

const NAMES: Record<MetricColumn, [string, string]> = {
  cost: ['Price', 'Preço'],
  tokens: ['Tokens', 'Tokens'],
  time: ['Time', 'Tempo'],
  lines: ['Code written', 'Código escrito'],
  steps: ['Steps', 'Passos'],
}

const ORDER: MetricColumn[] = ['cost', 'time', 'tokens', 'lines', 'steps']

/** The name of a measure; the time is the wait for the model where every test shows that one. */
const nameOf = ({ column, rows }: ToolNumbers[number]): [string, string] =>
  column === 'time' && rows.every((row) => row.metric === METRICS.modelTime)
    ? ['Wait', 'Espera']
    : NAMES[column]

const STATS: [Stat | 'half', [string, string]][] = [
  ['median', ['Median', 'Mediana']],
  ['mean', ['Mean', 'Média']],
  ['half', ['Middle half', 'Metade do meio']],
  ['best', ['Best', 'Melhor']],
  ['worst', ['Worst', 'Pior']],
]

/** What a measure has more or less of, for the measures that a job of the list has no word for. */
type Sizes = Record<'lower' | 'higher', [string, string]>

const MORE: Record<'tokens' | 'lines' | 'steps', Sizes & { one?: Sizes }> = {
  tokens: {
    lower: ['fewer tokens', 'tokens a menos'],
    higher: ['more tokens', 'tokens a mais'],
    one: { lower: ['fewer token', 'token a menos'], higher: ['more token', 'token a mais'] },
  },
  lines: { lower: ['less code', 'menos código'], higher: ['more code', 'mais código'] },
  steps: {
    lower: ['fewer steps', 'passos a menos'],
    higher: ['more steps', 'passos a mais'],
    one: { lower: ['fewer step', 'passo a menos'], higher: ['more step', 'passo a mais'] },
  },
}

function saidOf(language: LanguageId, column: MetricColumn, change: string): string {
  if (column === 'cost') return changeSaid(language, 'price', change)
  if (column === 'time') return changeSaid(language, 'wait', change)
  const [, sign, size = ''] = /^([+-])(.+)$/.exec(change) ?? []
  if (!sign || (size.endsWith('%') && Number.parseFloat(size.replace(',', '.')) < 1))
    return language === 'en' ? 'same' : 'igual'
  const sized = (isOne(language, size) && MORE[column].one) || MORE[column]
  const words = sized[sign === '-' ? 'lower' : 'higher']
  return `${size} ${words[language === 'en' ? 0 : 1]}`
}

/** The unit already stands beside it in the same row. */
const bare = (text = ''): string => text.replace(/^\D+/, '').replace(/ m?s$/, '')

function Half({ row }: { row: NumberRow }) {
  const { t, language } = useLanguage()
  const texts = amounts(language, row.metric, [row.before.p25, row.before.p75, row.after.p25, row.after.p75])
  return (
    <>
      {[0, 2].map((at) => (
        <td key={at}>
          {bare(texts[at])} {t('to', 'a')} {bare(texts[at + 1])}
        </td>
      ))}
      <td />
    </>
  )
}

/** Both values and, on the colour of the result, what changed. A change that may be chance is yellow, and so is a gain in doubt: the work of that side got worse. */
function Both({
  row,
  stat,
  column,
  doubt,
}: {
  row: NumberRow
  stat: Stat
  column: MetricColumn
  doubt?: boolean
}) {
  const { language } = useLanguage()
  const [before, after] = [statOf(row.before, stat, row.better), statOf(row.after, stat, row.better)]
  const { texts, marks } = duel(language, row, [before, after], row.verdict)
  const change =
    before === 0
      ? `+${amounts(language, row.metric, [after])[0] ?? ''}`
      : percent(language, (after / before - 1) * 100)
  const decided = row.verdict === 'improves' || row.verdict === 'worsens'
  const state = decided && !(doubt && marks[1] === 'better') ? marks[1] : undefined
  const tone = state === 'better' ? 'good' : state === 'worse' ? 'bad' : 'even'
  return (
    <>
      {texts.map((text, index) => (
        <td key={index}>{text}</td>
      ))}
      <td>
        {marks[1] !== 'equal' && /[1-9]/.test(change) && (
          <State is={tone}>{saidOf(language, column, change)}</State>
        )}
      </td>
    </>
  )
}

/** Whether the side of the tool is better in at least one of the lines. */
const gains = (language: LanguageId, row: NumberRow): boolean =>
  STATS.some(([stat]) => {
    if (stat === 'half') return false
    const both: [number, number] = [statOf(row.before, stat, row.better), statOf(row.after, stat, row.better)]
    return duel(language, row, both, row.verdict).marks[1] === 'better'
  })

function Row({
  row,
  column,
  test,
  head,
  named,
}: {
  row: NumberRow
  column: MetricColumn
  test: TestRow
  head: ToolHead
  named: boolean
}) {
  const { t, language, path } = useLanguage()
  const chance = row.verdict !== 'improves' && row.verdict !== 'worsens'
  const range = betweenOf(language, row.interval)
  const typical = head.tests.every(({ section }) => section !== 'jobs')
    ? t('a typical example', 'exemplo típico')
    : t('a typical job', 'tarefa típica')
  const doubt = test.answer?.spoiled ?? test.answer?.fewer
  const chanceSaid =
    row.verdict === 'no data'
      ? t('only counted, chance not checked', 'só contado, sem checar o acaso')
      : range
        ? `${typical}: ${range}`
        : t('too few tests for a range', 'poucos testes para uma faixa')
  const said = chance
    ? chanceSaid
    : doubt && gains(language, row) && t('a gain counts for nothing yet', 'um ganho ainda não conta')
  const why = `why-${column}-${row.id}`
  return (
    <section className="t-num k-card" data-chance={chance || undefined}>
      <h3>
        <Link to={path(`/${head.suite}/${head.tool}/tests/${test.id}`)}>{test.name[language]}</Link>
        <small id={why}>
          {[named && measureName(row.metric, language), said].filter(Boolean).join(', ')}
        </small>
      </h3>
      <table aria-describedby={why}>
        <thead>
          <tr>
            <td />
            <th scope="col">{t('Without', 'Sem')}</th>
            <th scope="col">{t('With', 'Com')}</th>
            <th scope="col">{t('Change', 'Diferença')}</th>
          </tr>
        </thead>
        <tbody>
          {STATS.map(([stat, name]) => (
            <tr key={stat}>
              <th scope="row">{t(...name)}</th>
              {stat === 'half' ? (
                <Half row={row} />
              ) : (
                <Both row={row} stat={stat} column={column} doubt={doubt} />
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  )
}

/** One measure at a time for every test: the middle, the mean, the spread and the two ends of both sides. */
export function AllNumbers({ head, measures }: { head: ToolHead; measures: ToolNumbers }) {
  const { t } = useLanguage()
  const [one, many] = head.tests.every(({ section }) => section !== 'jobs')
    ? [t('example', 'exemplo'), t('examples', 'exemplos')]
    : [t('job', 'tarefa'), t('jobs', 'tarefas')]
  const shown = measures.toSorted((a, b) => ORDER.indexOf(a.column) - ORDER.indexOf(b.column))
  const [first] = shown
  const only = first && shown.length === 1 ? t(...nameOf(first)) : undefined
  return (
    <div className="t-numbers">
      <Panel
        as="h2"
        title={only ?? t('One measure, every test', 'Uma medida, todos os testes')}
        actions={
          !only && (
            <Segmented
              name="measure"
              legend={t('Measure', 'Medida')}
              options={shown.map((shownOne) => ({ value: shownOne.column, label: t(...nameOf(shownOne)) }))}
            />
          )
        }
      >
        {shown.map((measure) => {
          const { column, rows } = measure
          const without = head.tests.length - rows.length
          const named = only ? {} : { role: 'group', 'aria-label': t(...nameOf(measure)) }
          return (
            <div key={column} data-measure={only ? undefined : column} {...named}>
              {rows.map((row) => {
                const test = head.tests.find((entry) => entry.id === row.id)
                return (
                  test && (
                    <Row
                      key={row.id}
                      row={row}
                      column={column}
                      test={test}
                      head={head}
                      named={column === 'tokens' && !only}
                    />
                  )
                )
              })}
              {without > 0 && (
                <p>
                  {without === 1
                    ? t('One other test does not have this measure.', 'Um outro teste não tem esta medida.')
                    : t(
                        `${without} other tests do not have this measure.`,
                        `Outros ${without} testes não têm esta medida.`,
                      )}
                </p>
              )}
            </div>
          )
        })}
      </Panel>
      <Panel as="h2" title={t('How to read it', 'Como ler')}>
        <Facts
          items={[
            [
              t('Median', 'Mediana'),
              t(
                `Put the ${many} in order and take the one in the middle.`,
                `Coloque em ordem e pegue o valor do meio.`,
              ),
            ],
            [
              t('Mean', 'Média'),
              t(
                `Add everything up and divide by the number of ${many}. One very large ${one} moves it a lot.`,
                `Some tudo e divida pelo número de ${many}. Um valor muito grande muda bastante o resultado.`,
              ),
            ],
            [
              t('Middle half', 'Metade do meio'),
              t(
                'What is left without the lowest and the highest quarter.',
                'O que sobra sem o quarto mais baixo e o quarto mais alto.',
              ),
            ],
            [
              t('Best and worst', 'Melhor e pior'),
              t(`One ${one} each, so chance weighs a lot.`, 'Um valor só, então o acaso pesa muito.'),
            ],
          ]}
        />
      </Panel>
    </div>
  )
}
