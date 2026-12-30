import { Link } from 'react-router'
import { Button } from '../../kit/button.tsx'
import { clay } from '../../kit/clay-pieces.ts'
import { Clay } from '../../kit/clay.tsx'
import { int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import type { LandingData } from './data.server.ts'

/** The benchmark itself: what is recorded, where the code is and the other pages. */
export function Open({ data }: { data: Pick<LandingData, 'claude' | 'examples' | 'repository' | 'tools'> }) {
  const { language, t, path } = useLanguage()
  const { claude, examples, repository, tools } = data
  const counts: [number, string][] = [
    [tools.length, t('tools tested', 'ferramentas testadas')],
    [claude.sessions, t('Claude sessions recorded', 'sessões do Claude gravadas')],
    [examples, t('examples to read', 'exemplos para ler')],
  ]
  const pages: [string, string, string][] = [
    [
      '/ai',
      t('All tools', 'Todas as ferramentas'),
      t('every number of every test', 'todos os números de cada teste'),
    ],
    [
      '/how',
      t('How we test', 'Como testamos'),
      t('jobs, checks and limits', 'tarefas, conferências e limites'),
    ],
    [
      '/skills',
      t('Skills', 'Skills'),
      t('what people give to coding agents', 'o que pessoas dão a agentes de código'),
    ],
    ['/vxc', 'VXC', t('our Go tools against the usual ones', 'nossas ferramentas Go contra as usuais')],
  ]
  return (
    <section className="lp-part lp-open" aria-labelledby="lp-open">
      <Clay piece={clay.toolboxTiny} size="4rem" />
      <h2 id="lp-open">{t('Test your own tool', 'Teste sua ferramenta')}</h2>
      <p>
        {t(
          'bench is open. Every job and every number is there to check and to run again.',
          'O bench é aberto. Cada tarefa e cada número podem ser conferidos e repetidos.',
        )}
      </p>
      <dl className="lp-figures">
        {counts.map(([count, label]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{int(language, count)}</dd>
          </div>
        ))}
      </dl>
      <p className="lp-doors">
        <Button icon="github-logo" href={repository}>
          {t('Code on GitHub', 'Código no GitHub')}
        </Button>
      </p>
      <ul className="lp-pages">
        {pages.map(([to, name, about]) => (
          <li key={to}>
            <Link to={path(to)} viewTransition>
              <b>{name}</b>
              <span>{about}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
