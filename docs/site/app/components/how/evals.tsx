import { RouteLink } from '../../kit/router/route-link.tsx'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { Badge } from '../../kit/marks.tsx'
import { Button } from '../../kit/button.tsx'
import { Count } from '../../kit/swap.tsx'
import { Facts } from '../../kit/page.tsx'
import { Panel } from '../../figures/panel.tsx'
import { vars } from '../../kit/cx.ts'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import { HIDDEN } from './claude.ts'
import { Command } from './command.tsx'
import type { EvalsData, Opened, Plan } from './how.server.ts'
import { More } from './more.tsx'
import { Fixed } from './pairs.tsx'

type Kind = EvalsData['kinds'][number]['kind']

/** How far one stroke is filled: by its own job, or up to the known total when the source tells nothing more. */
const fillOf = ({ shares, passed, total }: Opened['strips'][number], index: number): number => {
  const own = shares[index]
  if (own !== null && own !== undefined) return own
  return passed !== undefined && total ? Number(index < Math.round((shares.length * passed) / total)) : 0
}

function Strip({ strip }: { strip: Opened['strips'][number] }) {
  const { t, language } = useLanguage()
  const { passed, total } = strip
  return (
    <div className="how-strip" data-own={strip.own || undefined}>
      <dt>{displayTool(strip.name[language])}</dt>
      <dd>
        <span
          className="how-ticks k-groove"
          data-checked={passed !== undefined || undefined}
          style={vars({ '--count': strip.shares.length })}
          aria-hidden="true"
        >
          {strip.shares.map((_, index) => (
            <i key={index} style={vars({ '--share': Math.round(fillOf(strip, index) * 100) / 100 })} />
          ))}
        </span>
        <b>
          {passed !== undefined && total !== undefined ? (
            <Count>
              {t(
                `${int(language, passed)} of ${int(language, total)}`,
                `${int(language, passed)} de ${int(language, total)}`,
              )}
            </Count>
          ) : (
            t('no check', 'sem conferência')
          )}
        </b>
      </dd>
    </div>
  )
}

/** The eval drawn as it was run: a row for each side, a stroke for each job, filled as far as the work was right. */
function Drawing({ entry }: { entry: Opened }) {
  const { t, language } = useLanguage()
  const each = entry.strips.some((strip) => strip.shares.some((share) => share !== null))
  const total = entry.strips.some((strip) => strip.total !== undefined)
  const open = t(
    'One stroke is one job. No check of the work was published.',
    'Cada traço é uma tarefa. Nenhuma conferência do trabalho foi publicada.',
  )
  const known = each
    ? t(
        'One stroke is one job, filled as far as it is complete.',
        'Cada traço é uma tarefa, preenchido até onde ela está completa.',
      )
    : t(
        'One stroke is one job. The source tells how many were right, not which ones.',
        'Cada traço é uma tarefa. A fonte diz quantas ficaram certas, não quais.',
      )
  return (
    <figure className="how-drawing">
      <dl>
        {entry.strips.map((strip) => (
          <Strip key={strip.arm} strip={strip} />
        ))}
      </dl>
      <figcaption>
        {entry.check && <strong>{entry.check[language]}.</strong>} {each || total ? known : open}
        {entry.unchecked > 0 &&
          t(
            ` ${int(language, entry.unchecked)} more ${entry.unchecked === 1 ? 'job has' : 'jobs have'} no check and ${entry.unchecked === 1 ? 'is' : 'are'} not drawn.`,
            ` Mais ${int(language, entry.unchecked)} ${entry.unchecked === 1 ? 'tarefa não tem conferência e não aparece' : 'tarefas não têm conferência e não aparecem'} aqui.`,
          )}
      </figcaption>
    </figure>
  )
}

function Detail({ entry }: { entry: Opened }) {
  const { t, language, path } = useLanguage()
  return (
    <Panel
      as="h2"
      tool={entry.tool}
      title={entry.name[language]}
      note={displayTool(entry.tool)}
      actions={
        <Button main icon="list-checks" href={path(entry.page)}>
          {t('See the result', 'Ver o resultado')}
        </Button>
      }
      foot={
        <>
          <a href={entry.files.case.url}>{t('The test as a file', 'O teste em arquivo')}</a>
          <a href={entry.files.result.url}>{t('Every number it gave', 'Todos os números')}</a>
        </>
      }
    >
      <div className="how-detail">
        <p className="how-question">{entry.question[language]}</p>
        <Drawing entry={entry} />
        <Command label={t('Run it again', 'Rode de novo')} text={entry.command} />
      </div>
      <More title={t('How it is tested', 'Como é testado')}>
        <Facts
          items={[
            [t('What happens', 'O que acontece'), entry.how[language]],
            [t('Right or wrong', 'Certo ou errado'), entry.judge[language]],
            [t('Material', 'Material'), entry.tasks[language]],
            [t('Runs', 'Rodadas'), entry.runs[language]],
            [t('Still open', 'Fica em aberto'), entry.open[language]],
          ]}
        />
      </More>
    </Panel>
  )
}

/** The jobs with Claude before their first result: every job as an empty place, and one of them word for word. */
function Waiting({ plan }: { plan: Plan }) {
  const { t, language } = useLanguage()
  return (
    <Panel
      as="h2"
      title={t('Whole jobs with Claude', 'Tarefas inteiras com o Claude')}
      actions={<Badge tone="wait">{t('No result yet', 'Sem resultado ainda')}</Badge>}
      {...(plan.file && { foot: <a href={plan.file}>{t('The whole plan', 'O plano inteiro')}</a> })}
    >
      <div className="how-detail">
        <p className="how-question">
          {t(
            'What does a tool change when Claude does a whole job?',
            'O que uma ferramenta muda quando o Claude faz uma tarefa inteira?',
          )}
        </p>
      </div>
      <Fixed plan={plan} />
      <More title={t('The hidden tests of one job', 'Os testes ocultos de uma tarefa')}>
        <p>
          {t(
            'The job adds a function for clickable links to the library picocolors.',
            'A tarefa adiciona à biblioteca picocolors uma função para links clicáveis.',
          )}
        </p>
        <div className="how-hidden">
          {HIDDEN.map((group) => (
            <div key={group.id}>
              <h3>{group.name[language]}</h3>
              <ul>
                {group.tests.map((test) => (
                  <li key={test.en}>{test[language]}</li>
                ))}
              </ul>
            </div>
          ))}
        </div>
        <p>
          {t(
            'A careless answer passes the first group and fails in the other two. We tested that too.',
            'Uma resposta descuidada passa no primeiro grupo e falha nos outros dois. Isso também foi testado.',
          )}
        </p>
      </More>
    </Panel>
  )
}

const NARROW = '(width < 960px)'

/** On a phone the opened eval takes the place of the list, so the page has to start at its top. */
const toTop = () => {
  if (window.matchMedia(NARROW).matches) window.scrollTo(0, 0)
}

function Row({ to, open, name, count }: RowProps) {
  const { path } = useLanguage()
  return (
    <li>
      <RouteLink
        to={path(`/how/evals/${to}`)}
        aria-current={open ? 'true' : undefined}
        preventScrollReset
        onClick={toTop}
      >
        <span>{name}</span>
        <small>{count}</small>
      </RouteLink>
    </li>
  )
}

type RowProps = { to: string; open: boolean; name: string; count: ReactNode }

/** Every eval in a list, and the chosen one opened beside it; on a phone the list and the eval take turns. */
export function Evals({ data }: { data: EvalsData }) {
  const { t, language, path } = useLanguage()
  const names: Record<Kind, string> = {
    jobs: t('Whole jobs with Claude', 'Tarefas inteiras com o Claude'),
    pieces: t('One step, no Claude', 'Um passo, sem o Claude'),
    instrument: t('The scale itself', 'A própria balança'),
  }
  const { plan } = data
  return (
    <div className="how-evals" data-chosen={data.chosen || undefined}>
      <section className="how-list p-card k-card" aria-label={t('All evals', 'Todos os evals')}>
        {data.kinds
          .filter(({ kind, entries }) => entries.length > 0 || (kind === 'jobs' && plan))
          .map(({ kind, entries }) => (
            <div key={kind}>
              <h2>{names[kind]}</h2>
              <ul>
                {kind === 'jobs' && plan && (
                  <Row
                    to="claude"
                    open={!data.opened}
                    name={t('Understand, fix, build', 'Entender, consertar, criar')}
                    count={null}
                  />
                )}
                {entries.map((entry) => (
                  <Row
                    key={entry.id}
                    to={entry.id}
                    open={entry.id === data.opened?.id}
                    name={entry.name[language]}
                    count={int(language, entry.items)}
                  />
                ))}
              </ul>
            </div>
          ))}
      </section>
      <div className="how-opened">
        <Link className="how-back" to={path('/how/evals')}>
          {t('All evals', 'Todos os evals')}
        </Link>
        {data.opened ? <Detail entry={data.opened} /> : plan && <Waiting plan={plan} />}
      </div>
    </div>
  )
}
