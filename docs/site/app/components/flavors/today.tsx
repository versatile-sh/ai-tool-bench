import { Link } from 'react-router'
import { modelName } from '../../../src/data/model-name.ts'
import type { Refusal, SwitchOn } from '../../../src/data/short-outputs.server.ts'
import { int } from '../../../src/format.ts'
import { State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { WEB_PAGE, WEB_PAGE_BADGE, WEB_PAGE_HREF, WEB_PAGE_SAID } from '../select/web-page.ts'
import { kindWords, lengthWords, refusedWords } from './words.ts'
import { COUNTS, EXAM_AT, JSON_TEST, LOG_TEST, toneOfSaving, type FlavorRow } from './rows.ts'
import './today.css'

const dayOf = (language: string, day: string): string =>
  new Date(day).toLocaleDateString(language === 'en' ? 'en-GB' : 'pt-BR', {
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  })

function Job({ row }: { row: FlavorRow }) {
  const of = row.job
  const { t, language } = useLanguage()
  if (of.is === 'cheaper') {
    const size = Math.abs(of.change).toLocaleString(language, { maximumFractionDigits: 1 })
    return (
      <>
        <State is={toneOfSaving(row)}>{t(`${size}% cheaper`, `${size}% mais barata`)}</State>
        {of.asks && (
          <small>
            {t(
              'asks you first: some times, paths and addresses cut in the middle',
              'pergunta antes: algumas horas, caminhos e endereços cortados no meio',
            )}
          </small>
        )}
      </>
    )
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
  const { id, right, kind, day } = row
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
        ) : id === 'pasted log' ? (
          t('Pasted log', 'Log colado')
        ) : id === 'several commands' ? (
          t('Several commands', 'Vários comandos')
        ) : (
          <code>{id}</code>
        )}
      </th>
      <td data-label={labels[0]}>
        <b>{lengthWords(language, row).short}</b>
        <small>{lengthWords(language, row).counted}</small>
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
            {kind && <small>{kindWords(language, kind, id)}</small>}
          </>
        ) : (
          <small>{t('Not tested with Claude yet', 'Ainda não testado com o Claude')}</small>
        )}
      </td>
      <td data-label={labels[2]}>
        <Job row={row} />
      </td>
      <td data-label={labels[3]}>
        <time dateTime={day}>{dayOf(language, day)}</time>
      </td>
    </tr>
  )
}

/** A web page is the work of another tool, so its row says which one and why. */
function WebPage() {
  const { t, language, path } = useLanguage()
  return (
    <tr>
      <th scope="row">{t('Web page', 'Página web')}</th>
      <td colSpan={3} data-label={t('Instead of a flavor', 'No lugar de um flavor')}>
        <b>
          {t('html-to-markdown wins, Setsuzoku calls it', 'O html-to-markdown ganha, o Setsuzoku chama ele')}
        </b>
        <State is="even">{WEB_PAGE_BADGE[language]}</State>
        {WEB_PAGE_SAID.map((said) => (
          <small key={said.en}>{said[language]}</small>
        ))}
        <Link to={path(WEB_PAGE_HREF)}>{t('The test', 'O teste')}</Link>
      </td>
      <td data-label={t('Tested', 'Testado')}>
        <time dateTime={WEB_PAGE.day}>{dayOf(language, WEB_PAGE.day)}</time>
      </td>
    </tr>
  )
}

/** Every flavor in one table, with what the columns cannot say and the way to the answers behind them. */
export function FlavorsToday(props: { rows: FlavorRow[]; asked: SwitchOn['tests']; refusal: Refusal }) {
  const { rows, asked, refusal } = props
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
          <WebPage />
        </tbody>
      </table>
      <p>{refusedWords(language, refusal)}</p>
      <p>
        {t(
          'The forms for commands come with the next version, off until you switch them on.',
          'As formas para comandos vêm na próxima versão, desligadas até você ligar.',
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
      <p>
        {t(
          'The form for pasted logs comes with the next version, 0.3.0, and asks you first: some clock times, paths, network addresses and name=value pairs are cut in the middle, and Claude puts them together. It saves money and no time:',
          'A forma para logs colados vem com a próxima versão, a 0.3.0, e pergunta antes: algumas horas, caminhos, endereços de rede e pares nome=valor ficam cortados no meio, e o Claude os junta. Ela economiza dinheiro, não tempo:',
        )}{' '}
        <Link to={path(`/ai/flavors/tests/${LOG_TEST.id}`)}>
          {t(
            'the first words came 14% later, and in price there is no clear difference from logzip.',
            'as primeiras palavras chegaram 14% depois, e no preço não há diferença clara para o logzip.',
          )}
        </Link>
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
              {commands
                .map((one) => (one === 'several commands' ? t(one, 'vários comandos') : one))
                .join(', ')}
              :{' '}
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
      </ul>
    </section>
  )
}
