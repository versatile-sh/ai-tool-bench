import type { ReactNode } from 'react'
import { unnumberedWords } from '../../../src/data/counted.ts'
import { decisionWords, firstPartWords } from '../../../src/data/first-part.ts'
import { leanOf } from '../../../src/data/situation.ts'
import { TONE_MEANINGS, toneOf } from '../../../src/data/tone.ts'
import { typicalWords } from '../../../src/data/typical.ts'
import { int } from '../../../src/format.ts'
import { TYPICAL } from '../../../src/i18n/asked.ts'
import { Badge } from '../../kit/marks.tsx'
import { CommandLine } from '../../figures/code.tsx'
import { Facts } from '../../kit/page.tsx'
import { Fold } from '../../figures/fold.tsx'
import { Tabs } from '../../figures/tabs.tsx'
import { Phosphor, type Drawing } from '../../figures/drawing.tsx'
import { displayTool } from '../bench.tsx'
import { Comparison, partNote } from '../comparison.tsx'
import { Numbers } from '../numbers.tsx'
import { Average } from '../score/average.tsx'
import { Chat, Counted, Finding, idleWords, lower } from '../score/answer.tsx'
import type { Score } from '../score/data.server.ts'
import { useAsked } from '../score/heads.tsx'
import { tileNotes } from '../score/jobs.tsx'
import { chanceWords, useShown } from '../score/proofs.tsx'
import { StageBars } from '../score/stages.tsx'
import { Stated } from '../score/stated.tsx'
import { Table } from '../score/table.tsx'
import { headlineOf, isOpen, sentenceOf } from '../score/words.ts'
import { WentWrong } from '../score/wrong.tsx'
import { isPlain, sideName } from '../sides.ts'
import { useLanguage } from '../use-language.ts'
import type { OpenedTest } from './data.server.ts'
import { PerRight } from './measures.tsx'
import { shortName } from './short-names.ts'
import { runOf } from './summary.tsx'

type Language = ReturnType<typeof useLanguage>

/** One line of the details; `id` is what a chip under the headline leads to. */
type Line = [name: string, value: ReactNode, id?: string]

const LOCALES: Record<Language['language'], string> = { en: 'en-GB', 'pt-br': 'pt-BR' }

const dayOf = (date: string, language: Language['language']): string =>
  new Date(date).toLocaleDateString(LOCALES[language], { dateStyle: 'long', timeZone: 'UTC' })

function sidesText(test: OpenedTest, words: Language): string {
  const { t, language } = words
  const without = isPlain(test.base)
    ? t('nothing added', 'nada a mais')
    : displayTool(test.base.label[language])
  const own = (test.release?.[language] ?? displayTool(test.main.label[language])).replace(/\.$/, '')
  return t(`Without: ${without}. With: ${own}.`, `Sem: ${without}. Com: ${own}.`)
}

const linesOf = (rows: [name: string, value: string | undefined, id?: string][]): Line[] =>
  rows.flatMap(([name, value, id]): Line[] => (value ? [[name, value, id]] : []))

/** The whole name of a test, where the head of its tab has only the short one. */
function namedOf({ meta, brief }: OpenedTest, { t, language }: Language): Line[] {
  const short = shortName({ id: meta.id, name: brief.name })
  return short === brief.name ? [] : [[t('Test', 'Teste'), brief.name[language]]]
}

/** What a reader has to know beside the result: what stays open and how often the tool was used. */
function limitsOf(test: OpenedTest, { t, language }: Language): Line[] {
  const { brief, meta } = test
  const open = [brief.open[language], ...meta.status.reasons.map((reason) => reason[language])]
  const said = test.use?.hardly ?? test.use?.words
  const used = said && said.en !== test.score?.unused?.en ? said : undefined
  return linesOf([
    [t('What stays open', 'O que fica em aberto'), open.join(' ')],
    [t('Use of the tool', 'Uso da ferramenta'), used?.[language], 'use'],
  ])
}

/** The long sentence of a test, led by the one label of its result where nothing is proven. */
function showsOf({ brief, score }: OpenedTest, { language }: Language): string {
  const said = brief.shows[language]
  const answer = score?.answer
  return answer && !answer.proven && !score.unused
    ? headlineOf(answer)[language] + said.slice(said.indexOf(': '))
    : said
}

/** How the test was set up, one line for each thing a reader may ask. */
function setupOf(test: OpenedTest, words: Language): Line[] {
  const { t, language } = words
  const { brief, meta } = test
  const against = [sidesText(test, words), meta.notes.reference?.[language], meta.notes.idle?.[language]]
  const left = new Set(
    meta.leftOut.map((side) => `${displayTool(side.name[language])}: ${side.reason[language]}.`),
  )
  return linesOf([
    [t('How', 'Como'), brief.how[language]],
    [
      t('Parts', 'Partes'),
      test.main.lines
        .map((line) => partNote(line, words))
        .filter(Boolean)
        .join(' '),
    ],
    [t('What it shows', 'O que mostra'), displayTool(showsOf(test, words))],
    [t('The two sides', 'Os dois lados'), against.filter(Boolean).join(' ')],
    [t('Not judged', 'Sem avaliação'), [...left].join(' ')],
    [t('Date', 'Data'), meta.date && dayOf(meta.date, language)],
  ])
}

/** The verdict of the test as one sentence, or what is said where there is no verdict. */
function answerOfTest(score: Score, words: Language): ReactNode {
  const { t, language } = words
  const { answer, task, unused, first, findings } = score
  if (findings) return findings.sentence[language]
  if (unused) return unused[language]
  if (!answer) return undefined
  const said = sentenceOf(language, answer, task?.kept[language] ?? t('facts', 'fatos'))
  return (
    <>
      <Stated answer={answer} />: <Finding answer={answer} said={{ ...said, before: lower(said.before) }} />
      {answer.because && <small>{answer.because[language]}</small>}
      {first && <Badge>{(isOpen(answer) ? decisionWords : firstPartWords)(language, first)}</Badge>}
    </>
  )
}

/** Everything a reader may ask about the headline, one line each. */
function Scored({ test, score }: { test: OpenedTest; score: Score }) {
  const words = useLanguage()
  const { t, language } = words
  const shown = useShown(score, displayTool(test.main.label[language]))
  const asked = useAsked(shown.table)
  const { answer, task, unused, idle, wrong, worst, each, proofs, items } = score
  const { controls, sides, columns } = shown
  const noun = task && TYPICAL[task.items.en]
  const filled = (text: string): string => text.replace('{n}', String(score.asked?.jobs ?? items))
  const [jobs, ...run] = runOf({ ...test, model: test.meta.model }, words)
  const leans = answer !== undefined && leanOf(answer) !== undefined
  const chances = [
    chanceWords(language, shown, Boolean(score.first) || leans),
    ...(columns.job ? tileNotes(language, shown.rows, shown.proofs, columns.job) : []),
  ].filter(Boolean)
  const tone = unused ? 'none' : toneOf(answer).tone
  const answered = answerOfTest(score, words)
  const rows: (Line | false | undefined)[] = [
    answered !== undefined && [t('Answer', 'Resposta'), answered, 'answer'],
    answer?.because &&
      answer.because.en !== test.use?.hardly?.en && [t('Why', 'Por quê'), answer.because[language]],
    answer?.leftOut && [t('Left out', 'Ficou de fora'), answer.leftOut[language]],
    controls.length > 0 && [
      t('Compared with', 'Comparado com'),
      <>
        <p>{t('Compared with nothing installed:', 'Comparado com nada instalado:')}</p>
        <Tabs
          label={t('Control side', 'Lado de controle')}
          items={sides
            .filter(({ arm }) => arm === undefined || controls.some((one) => one.arm === arm))
            .map(({ arm, label, current }) => ({ to: asked(shown.sideKey, arm), label, current }))}
        />
      </>,
    ],
    [t('The question', 'A pergunta'), test.brief.question[language]],
    task && [t('We asked', 'Pedimos'), filled(task.asked[language])],
    task && [t('Right means', 'Certo é'), task.right[language]],
    [t('Run', 'Rodada'), [jobs, ...run].join(' · '), 'jobs'],
    answer && noun && [t('Typical', 'Típico'), typicalWords(language, noun, answer)],
    (wrong || worst) !== undefined && [
      t('Worst job', 'Pior tarefa'),
      <WentWrong key="worst" wrong={wrong} worst={worst} name={displayTool(test.main.label[language])} />,
      'worst',
    ],
    idle !== undefined && [t('Without it', 'Sem ela'), idleWords(language, idle)],
    chances.length > 0 && [t('Chance', 'Acaso'), chances.join(' ')],
    [
      t('Colours', 'Cores'),
      [
        TONE_MEANINGS[tone][language],
        columns.job && !columns.job.quiet
          ? t(
              'The colour is about this one job; the tiles say what holds for all.',
              'A cor fala só desta tarefa; os quadros acima dizem o que vale para todas.',
            )
          : '',
      ].join(' '),
    ],
    !columns.job && [
      t('Time and reasoning', 'Tempo e raciocínio'),
      t('Not tested: no AI ran in this test.', 'Sem teste: nenhuma IA rodou aqui.'),
    ],
    each !== undefined && [
      t('The same command in every row', 'O mesmo comando em cada linha'),
      <CommandLine key="each" of={each} />,
    ],
    items > proofs.length && [
      t('Without a row', 'Sem linha'),
      unnumberedWords(language, items - proofs.length),
    ],
  ]
  return (
    <Listed
      rows={[
        ...namedOf(test, words),
        ...rows.filter((row) => row !== false && row !== undefined),
        ...limitsOf(test, words),
      ]}
    />
  )
}

function Listed({ rows }: { rows: Line[] }) {
  return (
    <Facts
      items={rows.map(([name, value, id]) => [
        name,
        id === undefined ? (
          value
        ) : (
          <div id={`more-${id}`} tabIndex={-1}>
            {value}
          </div>
        ),
      ])}
    />
  )
}

function Others({ test }: { test: OpenedTest }) {
  const { t, language } = useLanguage()
  if (test.other.length === 0) return null
  return (
    <section className="s-others">
      <h3>
        {t('Other sides of this test', 'Outros lados deste teste')}
        <span>{test.other.map((side) => displayTool(side.label[language])).join(' · ')}</span>
      </h3>
      {test.other.map((side) => (
        <section className="other" key={side.arm} data-own={side.role === 'candidate' || undefined}>
          <h4>{displayTool(side.label[language])}</h4>
          <Comparison test={test} side={side} />
        </section>
      ))}
    </section>
  )
}

/** Every number of the test: each measure, how it was set up and counted, and the other sides. */
function Counts({ test }: { test: OpenedTest }) {
  const words = useLanguage()
  const { t, language } = words
  const { main, base, score } = test
  const names = [base, main].map((side) => sideName(side, test.tool, words))
  const name = displayTool(main.label[language])
  return (
    <div className="s-counts">
      {score && <Listed rows={setupOf(test, words)} />}
      {score && (
        <>
          {!score.card.model && (
            <Average
              rows={score.card.rows}
              proofs={score.proofs}
              kind={score.task?.items[language] ?? t('examples', 'exemplos')}
              lost={score.proofs.some((proof) => proof.lost !== undefined)}
            />
          )}
          <Table score={score} name={name} />
          {score.card.stages && (
            <StageBars sides={score.card.stages} name={name} besideWork={score.card.besideWork} />
          )}
          {!score.unused && <Counted score={score} />}
          {score.asked && (
            <div className="s-asked">
              <Chat asked={score.asked} />
            </div>
          )}
        </>
      )}
      <PerRight rights={test.rights} columns={3} />
      {main.lines.map((line, index) => (
        <Numbers
          key={line.part ?? main.arm}
          series={test.series[index] ?? []}
          arm={main.arm}
          names={names}
          about={main.lines.length > 1 ? `${int(language, line.items)} ${t('jobs', 'tarefas')}` : undefined}
        />
      ))}
      <Others test={test} />
    </div>
  )
}

const pill = (drawing: Drawing, said: string): ReactNode => (
  <>
    <Phosphor name={drawing} />
    {said}
  </>
)

/** The name that the three panels share, so that one is open at a time. */
const GROUP = 'test-more'

/** What stands behind a headline, closed until a reader asks: the details, every number and the raw data. */
export function More({ test }: { test: OpenedTest }) {
  const words = useLanguage()
  const { t } = words
  const { meta, score } = test
  return (
    <div className="s-more">
      <Fold name={GROUP} id="more-details" title={pill('eye', t('Details', 'Detalhes'))}>
        {score ? (
          <Scored test={test} score={score} />
        ) : (
          <Listed rows={[...namedOf(test, words), ...limitsOf(test, words), ...setupOf(test, words)]} />
        )}
      </Fold>
      <Fold name={GROUP} title={pill('list-checks', t('All numbers', 'Todos os números'))}>
        <Counts test={test} />
      </Fold>
      <Fold name={GROUP} title={pill('download-simple', t('Raw data', 'Dados brutos'))}>
        <p className="s-raw">
          <a href={meta.files.result.url}>{t('Raw data of the result', 'Dados brutos do resultado')}</a>
          <a href={meta.files.case.url}>{t('Setup of the test', 'Configuração do teste')}</a>
        </p>
      </Fold>
    </div>
  )
}
