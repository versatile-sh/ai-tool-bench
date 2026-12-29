import { Link } from 'react-router'
import { PROGRAM } from '../../../src/data/program.ts'
import { asOftenRight } from '../../../src/data/own.ts'
import { int } from '../../../src/format.ts'
import { State } from '../../kit/index.tsx'
import { share } from '../score/words.ts'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import type { SmallStart } from './data.server.ts'
import { GONE } from './words.ts'
import './start.css'

const WHOLE = 100

/** A start of Claude Code with four tools, as a choice of the person: what it saves and, right beside it, what it costs. */
export function SmallerStart({ of }: { of: SmallStart | undefined }) {
  const { t, language, path } = useLanguage()
  if (!of) return null
  const { four, gentle, jobs, projects, href, gone } = of
  const [without, own] = four.right
  const [saved, soon] = [share(language, four.change), share(language, four.soon)]
  const count = (value: number) => int(language, value)
  return (
    <section className="start k-card" aria-labelledby="smaller-start">
      <h2 id="smaller-start" className="k-titled">
        {t('Claude Code with four tools', 'Claude Code com quatro ferramentas')}
      </h2>
      <p>
        <State is="even">{t('Your choice', 'Você decide')}</State>{' '}
        {t(`${PROGRAM} never does this by itself.`, `O ${PROGRAM} nunca faz isso sozinho.`)}
      </p>
      <div className="start-sides">
        <div>
          <h3>{t(`${saved} cheaper job`, `Tarefa ${saved} mais barata`)}</h3>
          <TwoBars
            before={t('as it comes', 'como vem')}
            after={t('four tools', 'quatro ferramentas')}
            left={WHOLE + four.change}
            tone={asOftenRight(without, own) ? 'good' : 'even'}
          />
          <p>
            {t(
              `Working in a row, with less than an hour between two sessions: only ${soon} cheaper.`,
              `Trabalhando em seguida, com menos de uma hora entre duas sessões: só ${soon} mais barata.`,
            )}
          </p>
          <p>
            {t(
              `Right jobs: ${count(own.passed)} of ${count(own.total)}, against ${count(without.passed)} without it. No clear difference.`,
              `Tarefas certas: ${count(own.passed)} de ${count(own.total)}, contra ${count(without.passed)} sem isso. Sem diferença clara.`,
            )}
          </p>
        </div>
        <div>
          <h3>{t('What you give up', 'Do que você abre mão')}</h3>
          <ul>
            {GONE.map((one) => (
              <li key={one.en}>{one[language]}</li>
            ))}
          </ul>
          <a href={gone}>{t('The whole list', 'A lista completa')}</a>
        </div>
      </div>
      <p className="start-far">
        {t(
          `One recording so far: ${count(jobs)} jobs in ${count(projects)} small libraries, with one model.`,
          `Só uma gravação até agora: ${count(jobs)} tarefas em ${count(projects)} bibliotecas pequenas, com um modelo.`,
        )}
        {gentle &&
          gentle.right[1].passed < gentle.right[0].passed &&
          t(
            ` A milder start stays off: ${count(gentle.right[1].passed)} right jobs, against ${count(gentle.right[0].passed)} without it.`,
            ` Um começo mais suave fica desligado: ${count(gentle.right[1].passed)} tarefas certas, contra ${count(gentle.right[0].passed)} sem ele.`,
          )}{' '}
        <Link to={path(href)} viewTransition>
          {t('Open the test', 'Abrir o teste')}
        </Link>
      </p>
    </section>
  )
}
