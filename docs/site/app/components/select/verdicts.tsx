import { Link } from 'react-router'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import { PROGRAM } from '../../../src/data/program.ts'
import { Fold, State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { Coded } from './line.tsx'
import { Named } from './parts.tsx'
import type { Verdict, Verdicts as All } from './verdicts.server.ts'
import { CARD, MAYBE_LUCK, NEXT, partPath, rightWords } from './words.ts'
import './verdicts.css'

const GROUPS: { id: keyof All; name: Words; why: Words }[] = [
  {
    id: 'on',
    name: { en: 'It calls by itself', 'pt-br': 'Ele chama sozinho' },
    why: { en: 'It saves, and the work stays right.', 'pt-br': 'Economiza, e o trabalho continua certo.' },
  },
  {
    id: 'asks',
    name: { en: 'It asks you first', 'pt-br': 'Ele pergunta antes' },
    why: { en: 'It saves, but something gets lost.', 'pt-br': 'Economiza, mas algo se perde.' },
  },
  {
    id: 'never',
    name: { en: 'It never calls', 'pt-br': 'Ele nunca chama' },
    why: {
      en: 'It costs more, loses something or needs more tests.',
      'pt-br': 'Custa mais, perde algo ou precisa de mais testes.',
    },
  },
]

/** One result at first sight, and behind a click why, how many jobs were right and the test. */
function Line({ of }: { of: Verdict }) {
  const { t, language, path } = useLanguage()
  const { name, tool, ours, at, tone, badge, said, right, next, test } = of
  return (
    <li>
      <Fold
        title={
          <span className="vd-line">
            <span>
              <Named name={name} tool={tool} ours={ours} />
              {at && <small>{at[language]}</small>}
              {next && <small>{NEXT[language]}</small>}
            </span>{' '}
            <State is={tone}>{badge[language]}</State>
          </span>
        }
      >
        <div className="ren-why">
          {said.map((one) => (
            <p key={one.en}>
              <Coded>{one[language]}</Coded>
            </p>
          ))}
          {right && (
            <p>
              {rightWords(language, right)}
              {tone !== 'bad' && right.with < right.without && ` ${MAYBE_LUCK[language]}`}
            </p>
          )}
          {test && (
            <Link to={path(test.href)}>
              {t('The test', 'O teste')}: {test.name[language]}
            </Link>
          )}
        </div>
      </Fold>
    </li>
  )
}

/** The answer of the page: what our own program calls by itself, what it asks about first and what it never calls. */
export function Verdicts({ of, all }: { of: All; all: number }) {
  const { t, language, path } = useLanguage()
  return (
    <section className="vd" aria-label={t(`What ${PROGRAM} does`, `O que o ${PROGRAM} faz`)}>
      {GROUPS.filter(({ id }) => of[id].length > 0).map(({ id, name, why }) => (
        <section key={id} className="k-card" data-group={id} aria-labelledby={`vd-${id}`}>
          <h2 id={`vd-${id}`}>{name[language]}</h2>
          <p>{why[language]}</p>
          <ul>
            {of[id].map((one) => (
              <Line key={one.id} of={one} />
            ))}
          </ul>
          {id === 'never' && (
            <Link to={`${path(partPath('calls'))}#${CARD}`}>
              {t(
                `All ${int(language, all)} calls that we looked at, each with its reason`,
                `As ${int(language, all)} chamadas que olhamos, cada uma com o motivo`,
              )}
            </Link>
          )}
        </section>
      ))}
    </section>
  )
}
