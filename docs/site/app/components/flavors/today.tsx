import { Link } from 'react-router'
import { PAGE_LINKS } from '../../../src/data/flavor-lengths.ts'
import { modelName } from '../../../src/data/model-name.ts'
import type { SwitchOn } from '../../../src/data/short-outputs.server.ts'
import { int } from '../../../src/format.ts'
import { State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { lengthWords } from './words.ts'
import { COUNTS, EXAM_AT, JSON_TEST, type FlavorRow } from './rows.ts'
import './today.css'

const dayOf = (language: string, day: string): string =>
  new Date(day).toLocaleDateString(language === 'en' ? 'en-GB' : 'pt-BR', {
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  })

function Job({ of }: { of: FlavorRow['job'] }) {
  const { t, language } = useLanguage()
  if (of.is === 'cheaper') {
    const size = Math.abs(of.change).toLocaleString(language, { maximumFractionDigits: 1 })
    return <State is="good">{t(`${size}% cheaper`, `${size}% mais barata`)}</State>
  }
  if (of.is === 'untested')
    return <State is="even">{t('Not tested with Claude yet', 'Ainda não testado com o Claude')}</State>
  return (
    <>
      <State is="even">{t('Almost nothing', 'Quase nada')}</State>
      <small>{t('by estimate, not tested', 'por estimativa, sem teste')}</small>
    </>
  )
}

function Row({ row }: { row: FlavorRow }) {
  const { t, language } = useLanguage()
  const { id, right, job, day } = row
  const of = right && int(language, right.of)
  const labels = [
    t('Shorter text', 'Texto mais curto'),
    t('Right answers', 'Respostas certas'),
    t('Whole job', 'Tarefa inteira'),
    t('Tested', 'Testado'),
  ]
  return (
    <tr>
      <th scope="row">
        {id === 'json' ? (
          'JSON'
        ) : id === 'web page' ? (
          t('Web page', 'Página web')
        ) : id === 'several commands' ? (
          t('Several commands', 'Vários comandos')
        ) : (
          <code>{id}</code>
        )}
      </th>
      <td data-label={labels[0]}>
        <b>{lengthWords(language, row).short}</b>
        <small>{lengthWords(language, row).counted}</small>
        {id === 'web page' && (
          <small>
            {t(
              `All ${int(language, PAGE_LINKS)} links kept`,
              `Todos os ${int(language, PAGE_LINKS)} links mantidos`,
            )}
          </small>
        )}
      </td>
      <td data-label={labels[1]}>
        {right ? (
          <>
            <b>
              {int(language, right.short)} {t('of', 'de')} {of}
            </b>
            <small>
              {t('plain', 'comum')} {int(language, right.plain)} {t('of', 'de')} {of}
            </small>
          </>
        ) : (
          <small>{t('Not tested with Claude yet', 'Ainda não testado com o Claude')}</small>
        )}
      </td>
      <td data-label={labels[2]}>
        <Job of={job} />
      </td>
      <td data-label={labels[3]}>
        <time dateTime={day}>{dayOf(language, day)}</time>
      </td>
    </tr>
  )
}

/** Every flavor in one table, with what the columns cannot say and the way to the answers behind them. */
export function FlavorsToday({ rows, asked }: { rows: FlavorRow[]; asked: SwitchOn['tests'] }) {
  const { t, language, path } = useLanguage()
  return (
    <section className="ft k-card" aria-labelledby="ft-title">
      <h2 id="ft-title">{t('Every flavor, today', 'Todos os flavors, hoje')}</h2>
      <table>
        <thead>
          <tr>
            <th scope="col">Flavor</th>
            <th scope="col">{t('Shorter text', 'Texto mais curto')}</th>
            <th scope="col">{t('Right answers, short', 'Respostas certas, curta')}</th>
            <th scope="col">{t('Whole job', 'Tarefa inteira')}</th>
            <th scope="col">{t('Tested', 'Testado')}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <Row key={row.id} row={row} />
          ))}
        </tbody>
      </table>
      <p>
        {t(
          'The forms for commands and web pages come with the next version, off until you switch them on.',
          'As formas para comandos e páginas web vêm na próxima versão, desligadas até você ligar.',
        )}{' '}
        {t(
          'Whole jobs with the command forms are not tested.',
          'Tarefas inteiras com as formas de comandos não foram testadas.',
        )}{' '}
        {t(
          'The estimate covers only find, ls, git diff, git show and git blame.',
          'A estimativa cobre só find, ls, git diff, git show e git blame.',
        )}{' '}
        <a href={`${COUNTS}#in-a-whole-job`}>
          {t(
            'By our estimate from 1,701 recorded sessions: about 0.06% cheaper as they work today, at most 0.59% if they also worked beside other commands.',
            'Pela nossa estimativa em 1.701 sessões gravadas: cerca de 0,06% mais barata como funcionam hoje, no máximo 0,59% se funcionassem também ao lado de outros comandos.',
          )}
        </a>
      </p>
      <p>
        {t(
          'Each command that Claude was asked about stayed within the limit fixed before its test. That does not show that nothing is lost. More right answers with the short form are no sign of better work: most questions ask for just what it prints.',
          'Cada comando sobre o qual o Claude foi perguntado ficou dentro do limite fixado antes do seu teste. Isso não mostra que nada se perde. Mais respostas certas com a forma curta não são sinal de um trabalho melhor: a maioria das perguntas pede justo o que ela mostra.',
        )}
      </p>
      <ul className="ft-sources">
        <li>
          <Link to={path(`/ai/flavors/tests/${JSON_TEST.id}`)}>
            {t('JSON: the test of whole jobs', 'JSON: o teste de tarefas inteiras')}
          </Link>
        </li>
        {asked.map(({ commands, projects, model, href }) => (
          <li key={href}>
            <a href={href}>
              {commands.join(', ')}:{' '}
              {t(
                `every answer, ${int(language, projects)} projects, ${modelName(model)}`,
                `todas as respostas, ${int(language, projects)} projetos, ${modelName(model)}`,
              )}
            </a>
          </li>
        ))}
        <li>
          <a href={EXAM_AT}>
            {t(
              'Search, history, lists and several commands: the count without a model',
              'Buscas, histórico, listas e vários comandos: a contagem sem modelo',
            )}
          </a>
        </li>
        <li>
          <a href={`${COUNTS}#a-web-page`}>{t('Web page: the count', 'Página web: a contagem')}</a>
        </li>
      </ul>
    </section>
  )
}
