import { int } from '../../../src/format.ts'
import { Badge, Facts, Panel } from '../../kit/index.tsx'
import { Icon, displayTool } from '../bench.tsx'
import { Comparison, partNote } from '../comparison.tsx'
import { TestAnswer } from '../score/test-answer.tsx'
import { Numbers } from '../numbers.tsx'
import { isPlain, sideName } from '../sides.ts'
import { useLanguage } from '../use-language.ts'
import type { OpenedTest } from './data.server.ts'
import { PerRight } from './measures.tsx'
import { runOf } from './summary.tsx'

type Language = ReturnType<typeof useLanguage>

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

function factsOf(test: OpenedTest, words: Language): [string, string][] {
  const { t, language } = words
  const { brief, meta } = test
  const against = [sidesText(test, words), meta.notes.reference?.[language], meta.notes.idle?.[language]]
  const open = [brief.open[language], ...meta.status.reasons.map((reason) => reason[language])]
  const left = new Set(
    meta.leftOut.map((side) => `${displayTool(side.name[language])}: ${side.reason[language]}.`),
  )
  const rows: [string, string | undefined][] = [
    [t('The question', 'A pergunta'), brief.question[language]],
    [t('How', 'Como'), brief.how[language]],
    [
      t('Parts', 'Partes'),
      test.main.lines
        .map((line) => partNote(line, words))
        .filter(Boolean)
        .join(' '),
    ],
    [t('What it shows', 'O que mostra'), displayTool(brief.shows[language])],
    [t('What stays open', 'O que fica em aberto'), open.join(' ')],
    [t('The two sides', 'Os dois lados'), against.filter(Boolean).join(' ')],
    [
      t('Use of the tool', 'Uso da ferramenta'),
      test.use?.unused || test.use?.hardly ? undefined : test.use?.words[language],
    ],
    [t('Not judged', 'Sem avaliação'), [...left].join(' ')],
    [t('Date', 'Data'), meta.date && dayOf(meta.date, language)],
  ]
  return rows.flatMap(([name, value]) => (value ? [[name, value]] : []))
}

function Others({ test }: { test: OpenedTest }) {
  const { t, language } = useLanguage()
  if (test.other.length === 0) return null
  return (
    <details className="numbers">
      <summary>
        <Icon name="down" />
        {t('Other sides of this test', 'Outros lados deste teste')}
        <span>{test.other.map((side) => displayTool(side.label[language])).join(' · ')}</span>
      </summary>
      {test.other.map((side) => (
        <section className="other" key={side.arm} data-own={side.role === 'candidate' || undefined}>
          <h4>{displayTool(side.label[language])}</h4>
          <Comparison test={test} side={side} />
        </section>
      ))}
    </details>
  )
}

/** One opened test: answered first, then how it was run and every other number of it. */
export function TestPanel({ test }: { test: OpenedTest }) {
  const words = useLanguage()
  const { t, language } = words
  const { meta, main, base, brief, score } = test
  const names = [base, main].map((side) => sideName(side, test.tool, words))
  return (
    <div className="s-test">
      <div className="s-test-head">
        <h2>{brief.name[language]}</h2>
        {meta.status.provisional && !score?.first && <Badge>{t('Provisional', 'Provisório')}</Badge>}
        <p>{runOf({ ...test, model: meta.model }, words).join(' · ')}</p>
      </div>
      {test.use?.unused && <p className="s-unused">{test.use.words[language]}</p>}
      {score && <TestAnswer score={score} tool={test.tool} name={displayTool(main.label[language])} />}
      <details className="s-fold">
        <summary>
          {t('How it was tested', 'Como foi testado')}
          <span>{t('every number, and the raw data', 'todos os números e os dados brutos')}</span>
        </summary>
        <Panel
          tool={test.tool}
          foot={
            <>
              <a href={meta.files.result.url}>{t('Raw data', 'Dados brutos')}</a>
              <a href={meta.files.case.url}>{t('Setup of the test', 'Configuração do teste')}</a>
            </>
          }
        >
          <div className="t-facts">
            <Facts items={factsOf(test, words)} />
          </div>
          <PerRight rights={test.rights} columns={3} />
          {main.lines.map((line, index) => (
            <Numbers
              key={line.part ?? main.arm}
              series={test.series[index] ?? []}
              arm={main.arm}
              names={names}
              about={
                main.lines.length > 1 ? `${int(language, line.items)} ${t('jobs', 'tarefas')}` : undefined
              }
            />
          ))}
          <Others test={test} />
        </Panel>
      </details>
    </div>
  )
}
