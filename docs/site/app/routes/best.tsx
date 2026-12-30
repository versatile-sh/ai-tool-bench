import { Fragment } from 'react'
import { data, Link, type ShouldRevalidateFunctionArgs } from 'react-router'
import { NAMED_LOSS } from '../../src/data/choices.ts'
import { int } from '../../src/format.ts'
import { languageOf, localize } from '../../src/languages.ts'
import { DATA } from '../../src/machine/address.ts'
import { pageMeta } from '../../src/meta.ts'
import { AskAi } from '../components/ask-ai.tsx'
import { AtMost } from '../components/best/at-most.tsx'
import { best, type Best } from '../components/best/data.server.ts'
import { isPlace } from '../components/best/groups.ts'
import { Jobs } from '../components/best/jobs.tsx'
import { beyond } from '../components/select/beyond.server.ts'
import { select } from '../components/select/data.server.ts'
import { ProgramCall } from '../components/select/call.tsx'
import { smallStart } from '../components/start/data.server.ts'
import { SmallerStart } from '../components/start/start.tsx'
import { useLanguage } from '../components/use-language.ts'
import { Fold } from '../figures/fold.tsx'
import { Marked } from '../kit/marks.tsx'
import { PageHead } from '../figures/page.tsx'
import '../styles/best.css'
import type { Route } from './+types/best'

/** The choices of the benchmark, at an address that names a group of jobs or none; no such page before it has decided. */
export function loader({ params: { group } }: { params: { group?: string } }) {
  const found = best()
  if (!found || (group !== undefined && !isPlace(group))) throw data(null, { status: 404 })
  const calls = select()
  const next = (calls?.rows ?? []).flatMap(({ ours, next: comes, from }) =>
    ours && comes && from ? [from] : [],
  )
  return { ...found, beyond: beyond(), next, program: calls !== undefined, start: smallStart() }
}

/** All groups are in the page, so another one opens at once, without a question to the server. */
export const shouldRevalidate = ({
  currentParams,
  nextParams,
  defaultShouldRevalidate,
}: ShouldRevalidateFunctionArgs): boolean =>
  currentParams['group'] === nextParams['group'] && defaultShouldRevalidate

/** Localized title of the choices, the same at the address of a group. */
export function meta({
  location: { pathname },
  params: { group },
}: {
  location: { pathname: string }
  params: { group?: string }
}) {
  const { id } = languageOf(pathname)
  const whole = group && localize(id, '/best')
  return id === 'en'
    ? pageMeta(
        pathname,
        'Which AI tool is best for which job',
        'For each job the proven tool, or the closest one with what is missing. One rule for all.',
        whole,
      )
    : pageMeta(
        pathname,
        'Qual ferramenta de IA é melhor para qual tarefa',
        'Para cada tarefa, a ferramenta comprovada, ou a mais próxima com o que falta. Uma regra para todas.',
        whole,
      )
}

/** The questions of the rule in their order, and how many of the tested tools stop at each. */
function Questions({ rule, jobs, mixed }: Pick<Best, 'rule' | 'jobs' | 'mixed'>) {
  const { t, language } = useLanguage()
  const rows = jobs.flatMap((job) => job.rows).concat(mixed)
  return (
    <ol className="best-questions">
      {rule.map(({ reason, asks }) => {
        const stopped = rows.filter(
          ({ choice }) =>
            choice.reason === reason || (reason === 'no-quality' && choice.reason === NAMED_LOSS),
        ).length
        return (
          <li key={reason}>
            {asks[language]}{' '}
            {stopped > 0 && (
              <small>
                {t(
                  `${int(language, stopped)} ${stopped === 1 ? 'stops' : 'stop'} here`,
                  `${int(language, stopped)} ${stopped === 1 ? 'para' : 'param'} aqui`,
                )}
              </small>
            )}
          </li>
        )
      })}
    </ol>
  )
}

/** How the table is made and what it leaves out, all of it behind one label. */
function Chosen({ rule, jobs, mixed, waiting, open }: Omit<Best, 'dearer' | 'handed' | 'plain' | 'limit'>) {
  const { t, language, path } = useLanguage()
  const asked = int(language, rule.length)
  return (
    <Fold title={t('How we choose', 'Como escolhemos')}>
      <div className="best-rule">
        <p>
          {t(
            `A tool is proven when the answer to all ${asked} questions is yes. The first no decides.`,
            `Uma ferramenta é comprovada quando a resposta às ${asked} perguntas é sim. O primeiro não decide.`,
          )}
        </p>
        <Questions rule={rule} jobs={jobs} mixed={mixed} />
        {mixed.length > 0 && (
          <div>
            <p>
              {t(
                'Tests that mix several jobs choose nothing for a single one:',
                'Testes que misturam várias tarefas não escolhem nada para uma só:',
              )}
            </p>
            <ul>
              {mixed.map(({ choice, name, test }) => (
                <li key={`${choice.test} ${choice.side}`}>
                  {name}: {test ? <Link to={path(test.href)}>{test.name[language]}</Link> : choice.test}
                </li>
              ))}
            </ul>
          </div>
        )}
        {waiting.length > 0 && (
          <p>
            {t('Not tested yet:', 'Ainda sem teste:')}{' '}
            {waiting.map(({ tool, name, href }, index) => (
              <Fragment key={tool}>
                <span className="best-waits">
                  <Link to={path(href)}>{name}</Link>
                  {index < waiting.length - 1 && ','}
                </span>{' '}
              </Fragment>
            ))}
          </p>
        )}
        {open.map((sentence) => (
          <p key={sentence.en}>{sentence[language]}</p>
        ))}
        <a href={`${DATA}/best.json`}>{t('This table as JSON', 'Esta tabela em JSON')}</a>
      </div>
    </Fold>
  )
}

/** Which tool is best for which job, and why: one table, one rule. */
export default function Choices({ loaderData, params }: Route.ComponentProps) {
  const { t } = useLanguage()
  const { handed, next, beyond: others, limit, plain, program, start, ...found } = loaderData
  return (
    <div className="k-page p-cards best">
      <PageHead
        name={
          <>
            {t('Which is ', 'Qual a ')}
            <Marked>{t('best', 'melhor')}</Marked>{' '}
            <span className="best-for">{t('for what', 'para quê')}</span>
          </>
        }
        say={t(
          'The proven tool for each job, or nothing installed.',
          'A ferramenta comprovada de cada tarefa, ou sem instalar nada.',
        )}
      >
        <AskAi />
      </PageHead>
      <SmallerStart of={start} />
      <Jobs
        jobs={plain.concat(found.jobs)}
        handed={handed}
        next={next}
        beyond={others}
        asked={found.rule.length}
        place={params.group}
      >
        <Chosen {...found} />
      </Jobs>
      {limit && <AtMost {...limit} />}
      {program && <ProgramCall />}
    </div>
  )
}
