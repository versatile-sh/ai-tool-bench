import { Link } from 'react-router'
import { shareDuel } from '../../../src/data/duel.ts'
import type { PassRate } from '../../../src/data/ledger.ts'
import type { QualityVerdict } from '../../../src/data/model.ts'
import { int } from '../../../src/format.ts'
import { Icon } from '../../kit/icon.tsx'
import { Facts } from '../../kit/page.tsx'
import { Panel } from '../../figures/panel.tsx'
import { State, type Tone } from '../../figures/state.tsx'
import { useLanguage } from '../use-language.ts'
import type { Check, Fallen, TestRow, ToolHead } from './data.server.ts'

type Language = ReturnType<typeof useLanguage>

const SHOWN = 12

const VERDICTS: Record<QualityVerdict, [string, string]> = {
  held: ['Kept', 'Mantida'],
  better: ['Better', 'Melhor'],
  worse: ['Worse', 'Pior'],
  'not proven': ['No clear difference', 'Sem diferença clara'],
}

const TONES: Record<QualityVerdict, Tone> = {
  held: 'good',
  better: 'good',
  worse: 'bad',
  'not proven': 'even',
}

const toneOf = ({ after }: Check): Tone =>
  after && !after.unasked ? TONES[after.verdict ?? 'not proven'] : 'none'

const verdictOf = (check: Check, { t }: Language): string =>
  check.after?.unasked
    ? t('Only counted', 'Só contado')
    : check.after
      ? t(...VERDICTS[check.after.verdict ?? 'not proven'])
      : t('Not checked', 'Não conferida')

function triesOf(side: PassRate | undefined, { t, language }: Language): string | undefined {
  if (side?.passed === undefined || side.total === undefined) return undefined
  const [passed, total] = [int(language, side.passed), int(language, side.total)]
  return t(`${passed} of ${total}`, `${passed} de ${total}`)
}

/** How many cases got worse, got better and stayed the same. */
function changesOf({ fallen, better, same }: Check, { t, language }: Language): string {
  const counted = (count: number, one: string, many: string): string =>
    `${int(language, count)} ${count === 1 ? one : many}`
  return `${[
    counted(fallen.length, t('got worse', 'piorou'), t('got worse', 'pioraram')),
    counted(better, t('got better', 'melhorou'), t('got better', 'melhoraram')),
    counted(same, t('stayed the same', 'ficou igual'), t('stayed the same', 'ficaram iguais')),
  ].join(', ')}.`
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** The other checks of the same jobs, one sentence for each. */
function apartOf({ apart }: Check, words: Language): string {
  const { t, copy } = words
  return apart
    .flatMap(({ name, before, after }) => {
      const [without, own] = [triesOf(before, words), triesOf(after, words)]
      const said = capital(copy.ledger.measures[name] ?? name)
      return without && own
        ? [t(`${said}: ${without} without, ${own} with.`, `${said}: ${without} sem, ${own} com.`)]
        : []
    })
    .join(' ')
}

function Side({ check, index }: { check: Check; index: 0 | 1 }) {
  const words = useLanguage()
  const { t, language } = words
  const { before, after } = check
  if (!before || !after) return <span className="t-side" data-empty="" />
  const pair = shareDuel(language, [before.pct, after.pct], after.verdict)
  const mark = pair.marks[index]
  return (
    <span className="t-side" data-side={index === 0 ? 'without' : 'with'}>
      <small>{index === 0 ? t('Without', 'Sem') : t('With', 'Com')}</small>
      <b>{pair.texts[index]}</b>
      {mark === 'worse' && <State is={pair.chance || pair.small ? 'even' : 'bad'}>{pair.note}</State>}
      <small>{triesOf(index === 0 ? before : after, words)}</small>
    </span>
  )
}

function Item({ fallen }: { fallen: Fallen }) {
  const { t, path } = useLanguage()
  return (
    <li>
      {fallen.href ? <Link to={path(fallen.href)}>{fallen.item}</Link> : <span>{fallen.item}</span>}
      <small>
        {t(`${fallen.before} without, `, `${fallen.before} sem, `)}
        <State is="bad">{t(`${fallen.after} with`, `${fallen.after} com`)}</State>
      </small>
    </li>
  )
}

function Row({ check, row, head, only }: { check: Check; row: TestRow; head: ToolHead; only: boolean }) {
  const words = useLanguage()
  const { t, language, path } = words
  const link = path(`/${head.suite}/${head.tool}/tests/${row.id}`)
  const rest = check.fallen.length - SHOWN
  const apart = apartOf(check, words)
  const counted = check.fallen.length + check.better + check.same > 0
  return (
    <details className="t-check k-fold" open={only}>
      <summary>
        <span className="t-name">{row.name[language]}</span>
        <span className="t-what">{check.check?.[language]}</span>
        <Side check={check} index={0} />
        <Side check={check} index={1} />
        <span className="t-word">
          <State is={toneOf(check)}>{verdictOf(check, words)}</State>
        </span>
        <Icon name="caret-down" />
        {check.worst && (
          <span className="t-worst">
            {t('Worst project: ', 'Projeto que mais perdeu: ')}
            {check.worst.name}, {triesOf(check.worst.reference, words)} {t('right without, ', 'certas sem, ')}
            <em>{triesOf(check.worst.candidate, words)}</em>
            {t(' with.', ' com.')}
          </span>
        )}
      </summary>
      <div className="k-fold-body">
        <Facts
          items={[
            [
              t('How it is checked', 'Como é conferida'),
              capital(check.judge?.[language] ?? t('Nobody checked it.', 'Ninguém conferiu.')),
            ],
            ...(check.counts
              ? [
                  [t('What counts as right', 'O que conta como certo'), check.counts[language]] as [
                    string,
                    string,
                  ],
                ]
              : []),
            ...(apart ? [[t('Counted apart', 'Contado à parte'), apart] as [string, string]] : []),
            ...(counted
              ? [[t('Case by case', 'Caso a caso'), changesOf(check, words)] as [string, string]]
              : []),
          ]}
        />
        {check.fallen.length > 0 && (
          <ul className="t-fallen">
            {check.fallen.slice(0, SHOWN).map((fallen) => (
              <Item key={fallen.item} fallen={fallen} />
            ))}
          </ul>
        )}
        <p>
          {rest > 0 && t(`And ${int(language, rest)} more. `, `E mais ${int(language, rest)}. `)}
          <Link to={link}>{t('Open the test', 'Abrir o teste')}</Link>
        </p>
      </div>
    </details>
  )
}

/** How each test checks that the work is right, what both sides passed and the cases that got worse. */
export function Quality({ head, checks }: { head: ToolHead; checks: Check[] }) {
  const { t } = useLanguage()
  const only = checks.length === 1
  return (
    <div className="t-quality">
      <Panel
        as="h2"
        title={t('Is the work still right?', 'O trabalho continua certo?')}
        note={
          only
            ? undefined
            : t('open a row to see how it was checked', 'abra uma linha para ver como foi conferido')
        }
      >
        <p className="t-check-head" aria-hidden="true">
          <span>{t('Test', 'Teste')}</span>
          <span>{t('What was counted', 'O que foi contado')}</span>
          <span data-side="without">{t('Without', 'Sem')}</span>
          <span data-side="with">{t('With', 'Com')}</span>
          <span>{t('Quality', 'Qualidade')}</span>
          <span />
        </p>
        {checks.map((check) => {
          const row = head.tests.find((test) => test.id === check.id)
          return row && <Row key={check.id} check={check} row={row} head={head} only={only} />
        })}
      </Panel>
    </div>
  )
}
