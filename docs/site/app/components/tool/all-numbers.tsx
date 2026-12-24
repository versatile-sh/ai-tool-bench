import { Link } from 'react-router'
import { amounts, duel, statOf, type Stat } from '../../../src/data/duel.ts'
import { percent } from '../../../src/format.ts'
import { METRICS } from '../../../src/data/scorecard.ts'
import type { MetricColumn } from '../../../src/data/ledger.ts'
import { Facts, Panel, Segmented } from '../../kit/index.tsx'
import { measureName } from '../comparison.tsx'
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

/** The unit already stands beside it in the same row. */
const bare = (text = ''): string => text.replace(/^\D+/, '').replace(/ m?s$/, '')

function Half({ row }: { row: NumberRow }) {
  const { t, language } = useLanguage()
  const texts = amounts(language, row.metric, [row.before.p25, row.before.p75, row.after.p25, row.after.p75])
  return [0, 2].map((at) => (
    <dd key={at} data-side={at === 0 ? 'without' : 'with'}>
      {bare(texts[at])} {t('to', 'a')} {bare(texts[at + 1])}
    </dd>
  ))
}

type State = 'better' | 'mid' | 'worse'

/** Both values, and on the side with the tool what changed; a change that may be chance has no colour, and a gain in doubt is one whose quality is not held. */
function Both({ row, stat, doubt }: { row: NumberRow; stat: Stat; doubt?: boolean }) {
  const { language } = useLanguage()
  const [before, after] = [statOf(row.before, stat, row.better), statOf(row.after, stat, row.better)]
  const { texts, marks } = duel(language, row, [before, after], row.verdict)
  const change =
    before === 0
      ? `+${amounts(language, row.metric, [after])[0] ?? ''}`
      : percent(language, (after / before - 1) * 100)
  const decided = row.verdict === 'improves' || row.verdict === 'worsens'
  const state: State | undefined =
    !decided || marks[1] === 'equal' ? undefined : doubt && marks[1] === 'better' ? 'mid' : marks[1]
  return texts.map((text, index) => (
    <dd key={index} data-side={index === 0 ? 'without' : 'with'}>
      {text}
      {index === 1 && marks[1] !== 'equal' && /[1-9]/.test(change) && (
        <small data-state={state}>{change}</small>
      )}
    </dd>
  ))
}

function Row({ row, test, head, named }: { row: NumberRow; test: TestRow; head: ToolHead; named: boolean }) {
  const { t, language, path } = useLanguage()
  const chance = row.verdict !== 'improves' && row.verdict !== 'worsens'
  const said =
    row.verdict === 'no data' ? t('no verdict', 'sem veredito') : t('may be chance', 'pode ser acaso')
  return (
    <section className="t-num" data-chance={chance || undefined}>
      <h3>
        <Link to={path(`/${head.suite}/${head.tool}/tests/${test.id}`)}>{test.name[language]}</Link>
        <small>
          {[named && measureName(row.metric, language), chance && said].filter(Boolean).join(', ')}
        </small>
      </h3>
      <dl>
        <div aria-hidden="true">
          <dt />
          <dd data-side="without">{t('Without', 'Sem')}</dd>
          <dd data-side="with">{t('With', 'Com')}</dd>
        </div>
        {STATS.map(([stat, name]) => (
          <div key={stat}>
            <dt>{t(...name)}</dt>
            {stat === 'half' ? <Half row={row} /> : <Both row={row} stat={stat} doubt={test.answer?.doubt} />}
          </div>
        ))}
      </dl>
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
        <div className="t-num-head" aria-hidden="true">
          <span>{t('Test', 'Teste')}</span>
          <span />
          {STATS.map(([stat, name]) => (
            <span key={stat}>{t(...name)}</span>
          ))}
        </div>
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
        <div className="t-facts">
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
        </div>
      </Panel>
    </div>
  )
}
