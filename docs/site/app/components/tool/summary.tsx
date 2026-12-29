import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { displayTool, modelName } from '../bench.tsx'
import { asideOf } from '../results/words.ts'
import { Finding, lower } from '../score/answer.tsx'
import { sentenceOf } from '../score/words.ts'
import { Stated } from '../score/stated.tsx'
import { Tested } from '../score/tested.tsx'
import { TestAnswer } from '../score/test-answer.tsx'
import { useLanguage } from '../use-language.ts'
import { Commands } from './commands.tsx'
import type { Lead, ToolHead, ToolSummary } from './data.server.ts'
import { NOT_RELEASED } from '../../../src/data/release.ts'

type Language = ReturnType<typeof useLanguage>

type Speech = Pick<Language, 'language' | 't'>

/** True for a test that compares texts: no model did a job in it. */
export const isDirect = (model?: string): boolean => !model || model === 'none'

/** How often each job ran on one side, as one number or as a span. */
const often = ([from, to]: [number, number], { t }: Speech): string =>
  from === to
    ? t(`${to} ${to === 1 ? 'run' : 'runs'} per side`, `${to} ${to === 1 ? 'vez' : 'vezes'} de cada lado`)
    : t(`${from} to ${to} runs per side`, `de ${from} a ${to} vezes de cada lado`)

/** On what a test ran and how often, as short facts in one line. */
export function runOf(
  { model, count, main }: Pick<Lead, 'model' | 'count'> & { main: Pick<Lead['main'], 'runs'> },
  words: Speech,
): string[] {
  const { t, language } = words
  const n = int(language, count)
  if (isDirect(model)) return [t(`${n} examples, no AI model`, `${n} exemplos, sem modelo de IA`)]
  const { runs } = main
  return [t(`${n} jobs`, `${n} tarefas`), ...(runs ? [often(runs, words)] : []), modelName(model ?? '', t)]
}

/** The side that was tested, when its name or its version says more than the head of the page. */
function versionOf(lead: Lead, head: ToolHead, { t, language }: Language): string | undefined {
  const label = displayTool(lead.main.label[language])
  const tested = head.tests.find((test) => test.id === lead.id)
  const version = tested?.version
  if (tested?.unreleased) return `${label}, ${NOT_RELEASED[language]}`
  if (!version || head.versions.length < 2)
    return label
      .replace(version ?? '', '')
      .trim()
      .toLowerCase() === head.name.toLowerCase()
      ? undefined
      : label
  const own = label.includes(version) ? label : `${label} ${version}`
  return head.newest
    ? `${own} (${version === head.newest ? t('newest', 'a mais nova') : t('older', 'mais antiga')})`
    : own
}

/** What the other tests with whole jobs found, so that the first screen does not answer for one way of use only. */
function Also({ tests }: { tests: Lead[] }) {
  const { language } = useLanguage()
  return tests.map(({ id, brief, model, score }) => {
    const { answer, task } = score ?? {}
    if (isDirect(model) || !answer || !task) return null
    const said = sentenceOf(language, answer, task.kept[language])
    return (
      <p className="t-also" key={id}>
        <a href={`#${id}`}>{brief.name[language]}</a>: <Stated answer={answer} />,{' '}
        <Finding answer={answer} said={{ ...said, before: lower(said.before) }} />{' '}
        <small>
          <Tested score={score ?? {}} />
        </small>
      </p>
    )
  })
}

function Block({
  head,
  lead,
  aside,
  order,
  also,
}: {
  head: ToolHead
  lead: Lead
  aside: string[]
  order?: string
  also?: ReactNode
}) {
  const words = useLanguage()
  const { t, language, path } = words
  const why = [displayTool(lead.reason[language]), ...aside]
  const about = [versionOf(lead, head, words), ...runOf(lead, words)].filter(Boolean).join(' · ')
  return (
    <>
      <div className="s-test-head">
        <h2>{lead.brief.name[language]}</h2>
        <p>{about}</p>
        <Link to={path(`/${head.suite}/${head.tool}/tests/${lead.id}`)}>
          {t('Open the test', 'Abrir o teste')}
        </Link>
      </div>
      {!lead.score && lead.unused && <p className="s-unused">{lead.unused[language]}</p>}
      {lead.score && (
        <TestAnswer
          score={lead.score}
          tool={head.tool}
          name={head.name}
          why={<p>{why.join(' ')}</p>}
          order={order}
          also={also}
        />
      )}
    </>
  )
}

/** A tool answered with every example: the tests with an AI first, and its single steps under them. */
export function Summary({ head, summary }: { head: ToolHead; summary: ToolSummary }) {
  const words = useLanguage()
  const { lead, others, commands, entry, listed } = summary
  const aside = (one: Lead): string[] => (one.id === listed ? asideOf(entry, words) : [])
  return (
    <div className="t-summary">
      <Block head={head} lead={lead} aside={aside(lead)} also={<Also tests={others} />} />
      {commands.length > 0 && (
        <Commands rows={commands} name={head.name} home={`/${head.suite}/${head.tool}/tests`} />
      )}
      {others.map((other) => (
        <div className="t-steps" id={other.id} key={other.id}>
          <Block head={head} lead={other} aside={aside(other)} order={`sort-${other.id}`} />
        </div>
      ))}
    </div>
  )
}
