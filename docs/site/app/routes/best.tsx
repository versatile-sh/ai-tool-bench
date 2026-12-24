import { Fragment } from 'react'
import { data, Link } from 'react-router'
import { NAMED_LOSS } from '../../src/data/choices.ts'
import { int } from '../../src/format.ts'
import { languageOf } from '../../src/languages.ts'
import { DATA } from '../../src/machine/address.ts'
import { pageMeta } from '../../src/meta.ts'
import { AskAi } from '../components/ask-ai.tsx'
import { AtMost } from '../components/best/at-most.tsx'
import { best, type Best } from '../components/best/data.server.ts'
import { BestTable } from '../components/best/table.tsx'
import { Today } from '../components/best/today.tsx'
import { select } from '../components/select/data.server.ts'
import { ProgramCall } from '../components/select/call.tsx'
import { countsSaid } from '../components/select/words.ts'
import { useLanguage } from '../components/use-language.ts'
import { Fold, Marked, PageHead, Part } from '../kit/index.tsx'
import '../styles/best.css'
import type { Route } from './+types/best'

/** The choices of the benchmark; there is no such page before it has decided. */
export function loader() {
  const found = best()
  if (!found) throw data(null, { status: 404 })
  return { ...found, ours: select()?.counts }
}

/** Localized title of the choices. */
export const meta = ({ location }: Route.MetaArgs) =>
  languageOf(location.pathname).id === 'en'
    ? pageMeta(
        location.pathname,
        'Which AI tool is best for which job',
        'For each job the proven tool, or the closest one with what is missing. One rule for all.',
      )
    : pageMeta(
        location.pathname,
        'Qual ferramenta de IA é melhor para qual tarefa',
        'Para cada tarefa, a ferramenta comprovada, ou a mais próxima com o que falta. Uma regra para todas.',
      )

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

/** Which tool is best for which job, and why: one table, one rule. */
export default function Choices({ loaderData }: Route.ComponentProps) {
  const { t, language, path } = useLanguage()
  const { today, rule, limit, plain, jobs, mixed, waiting, open, ours } = loaderData
  const asked = int(language, rule.length)
  return (
    <div className="p-page p-cards best">
      <PageHead
        name={
          <>
            {t('Which is ', 'Qual é a ')}
            <Marked>{t('best', 'melhor')}</Marked>
            {t(' for what', ' para quê')}
          </>
        }
        say={t(
          'For each job the proven tool, or the closest one with what is missing.',
          'Para cada tarefa, a ferramenta comprovada, ou a mais próxima com o que falta.',
        )}
      >
        <AskAi />
      </PageHead>
      <Today {...today} />
      {limit && <AtMost {...limit} />}
      <Part id="best-jobs" title={t('Jobs and their tools', 'Tarefas e suas ferramentas')}>
        <div className="best-scope">
          <BestTable jobs={plain.concat(jobs)} asked={rule.length} />
        </div>
        <footer className="best-foot">
          <div>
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
          </div>
          <a href={`${DATA}/best.json`}>{t('This table as JSON', 'Esta tabela em JSON')}</a>
        </footer>
      </Part>
      {ours && (
        <ProgramCall>
          {t('It reads this table: ', 'Ele lê esta tabela: ')}
          {countsSaid(language, ours)}.
        </ProgramCall>
      )}
      <div className="p-card k-card">
        <Fold
          title={t(`The ${asked} questions`, `As ${asked} perguntas`)}
          note={t(
            'A tool is proven when every answer is yes. The first no decides.',
            'Uma ferramenta é comprovada quando toda resposta é sim. O primeiro não decide.',
          )}
        >
          <Questions rule={rule} jobs={jobs} mixed={mixed} />
        </Fold>
        {mixed.length > 0 && (
          <Fold
            title={t('Tests that mix several jobs', 'Testes que misturam várias tarefas')}
            note={t('They choose nothing for a single job.', 'Eles não escolhem nada para uma tarefa só.')}
          >
            <ul className="best-mixed">
              {mixed.map(({ choice, name, test }) => (
                <li key={`${choice.test} ${choice.side}`}>
                  {name}: {test ? <Link to={path(test.href)}>{test.name[language]}</Link> : choice.test}
                </li>
              ))}
            </ul>
          </Fold>
        )}
      </div>
    </div>
  )
}
