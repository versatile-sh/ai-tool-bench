import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { PROGRAM, PROGRAM_ID } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import { Fold } from '../../figures/fold.tsx'
import { State } from '../../figures/state.tsx'
import { clay } from '../../kit/clay-pieces.ts'
import { Clay } from '../../kit/clay.tsx'
import { ToolIcon } from '../bench.tsx'
import { COUNTS } from '../flavors/rows.ts'
import { Command } from '../how/command.tsx'
import { useLanguage } from '../use-language.ts'
import type { Called, Gains as All, Own, Side } from './gains.server.ts'
import { LightStart } from './light-start.tsx'
import { Coded } from './line.tsx'
import { Named } from './parts.tsx'
import { LOSES_SOME, STARTED, Turn, Version, Way, WHOLE } from './way.tsx'
import { CARD, MAYBE_LUCK, partPath, rightWords } from './words.ts'
import './gains.css'

const GROUPS: Record<'called' | 'own' | 'alone', { name: Words; why: Words }> = {
  called: {
    name: { en: 'A tool wins: it is called', 'pt-br': 'A ferramenta ganha: ela é chamada' },
    why: { en: 'Only for the work where it won.', 'pt-br': 'Só no trabalho em que ela ganhou.' },
  },
  own: {
    name: { en: 'A tool loses: ours does it', 'pt-br': 'A ferramenta perde: a nossa faz' },
    why: {
      en: 'A short form of our own, for the same work. Some rows show that the other tool loses nothing there.',
      'pt-br':
        'Uma forma curta nossa, para o mesmo trabalho. Algumas linhas mostram que ali a outra ferramenta não perde nada.',
    },
  },
  alone: {
    name: { en: 'No tool wins: none is called', 'pt-br': 'Nenhuma ganha: nenhuma é chamada' },
    why: {
      en: 'Claude works as always. That avoids a loss; it is no saving.',
      'pt-br': 'O Claude trabalha como sempre. Isso evita uma perda, não é economia.',
    },
  },
}

const Sentences = ({ of, children }: { of: Words[]; children?: ReactNode }) => {
  const { language } = useLanguage()
  return (
    <div className="ren-why">
      {of.map((one) => (
        <p key={one.en}>
          <Coded>{one[language]}</Coded>
        </p>
      ))}
      {children}
    </div>
  )
}

const afterOf = (part: Called['part']): number | undefined => part?.is

/** One tool with one result; behind a click why, how many jobs were right and the test. */
function Line({ of, most }: { of: Called; most: number }) {
  const { t, language, path } = useLanguage()
  const { name, tool, ours, at, tone, badge, part, said, right, when, chance, test } = of
  const luck = right && tone !== 'bad' && right.with < right.without
  const reasons = [
    when?.how === 'asks' && LOSES_SOME[language],
    chance && t('may be chance', 'pode ser acaso'),
    at?.[language],
  ].filter((one): one is string => Boolean(one))
  return (
    <Way
      name={<Named name={name} tool={tool} ours={ours} />}
      state={when && <Turn how={when.how} />}
      after={afterOf(part)}
      most={most}
      tone={part?.of === 'text' ? 'bad' : tone}
      number={badge[language]}
      reason={reasons.join(', ')}
    >
      <Sentences of={said}>
        {right && (
          <p>
            {rightWords(language, right)}
            {luck && ` ${MAYBE_LUCK[language]}`}
          </p>
        )}
        {when && <Version of={when} />}
        {test && (
          <Link to={path(test.href)}>
            {t('The test', 'O teste')}: {test.name[language]}
          </Link>
        )}
      </Sentences>
    </Way>
  )
}

/** What another tool did for the same work: its result and a few quiet words. */
function Other({ of }: { of: Side }) {
  const { language } = useLanguage()
  const { name, tool, tone, badge, notes } = of
  return (
    <li>
      <span className="gn-who">
        {tool && <ToolIcon tool={tool} />}
        {name && <b>{name[language]}</b>} <State is={tone}>{badge[language]}</State>
      </span>{' '}
      <small>{notes.map((one) => one[language]).join(', ')}</small>
    </li>
  )
}

/** One kind of work: what ours does, and behind a click what the others did. */
function Kind({ of }: { of: Own }) {
  const { t, language, path } = useLanguage()
  const { name, typed, others, own, when, said, links, way } = of
  const notes = own.notes.filter((one) => one.en !== own.reason?.en)
  return (
    <Way
      name={
        <span className="gn-work">
          <b>{name[language]}</b> {typed && <code>{typed}</code>}
        </span>
      }
      state={<Turn how={when.how} />}
      after={own.change === undefined ? undefined : WHOLE + own.change}
      tone={own.tone}
      number={own.badge[language]}
      reason={own.reason?.[language]}
    >
      <ul className="gn-others">
        {others.map((one) => (
          <Other key={one.name?.en ?? ''} of={one} />
        ))}
        {others.length === 0 && (
          <li>
            <small>{t('No other tool tested', 'Nenhuma outra ferramenta testada')}</small>
          </li>
        )}
      </ul>
      <p className="gn-kept">{notes.map((one) => one[language]).join(', ')}</p>
      <Sentences of={said}>
        <Version of={when} />
        <p className="gn-links">
          {links.map(({ name: to, href }) =>
            href.startsWith('/') ? (
              <Link key={href} to={path(href)}>
                {to[language]}
              </Link>
            ) : (
              <a key={href} href={href}>
                {to[language]}
              </a>
            ),
          )}
        </p>
        {way && (
          <Command
            label={t(
              `From ${when.version} on, this switches it on`,
              `A partir da ${when.version}, isto liga`,
            )}
            text={`${PROGRAM_ID} switch ${way} on`}
          />
        )}
      </Sentences>
    </Way>
  )
}

function Head({ id, children }: { id: keyof typeof GROUPS; children?: ReactNode }) {
  const { language } = useLanguage()
  const { name, why } = GROUPS[id]
  return (
    <div className="gn-head">
      <h3 id={`gn-${id}`}>{name[language]}</h3>
      <p>{why[language]}</p>
      {children}
    </div>
  )
}

/** The forms that people know first, in this order; the others stand behind one click. */
const KNOWN = ['grep', 'find', 'ls', 'git diff', 'git log', 'several commands', 'json', 'pasted log']

const mostOf = (all: Called[]): number => Math.max(WHOLE, ...all.map(({ part }) => part?.is ?? 0))

/** The answer of the page: where a tool wins, where ours does the work, and where nothing is called. */
export function Gains({ of, all }: { of: All; all: number }) {
  const { t, language, path } = useLanguage()
  const { called, own, alone, further, start, refused } = of
  const first = KNOWN.flatMap((id) => own.find((one) => one.id === id) ?? [])
  const rest = own.filter((one) => !KNOWN.includes(one.id))
  const most = mostOf([...alone, ...further])
  const started = [...called, ...own].some((one) => one.when?.how === 'start')
  return (
    <section className="gn" aria-labelledby="gn">
      <header>
        <Clay piece={clay.scaleTiny} size="4rem" />
        <h2 id="gn">{t('Every loss has an answer.', 'Toda perda tem resposta.')}</h2>
        <p>
          {t(
            `What each tool did in our tests, and what ${PROGRAM} does there. Each number comes from its own test, so they do not add up.`,
            `O que cada ferramenta fez nos nossos testes, e o que o ${PROGRAM} faz ali. Cada número vem do seu próprio teste, então eles não se somam.`,
          )}
        </p>
        <ul className="gn-key">
          <li data-tone="none">{t('as normal', 'como sempre')}</li>
          <li data-tone="good">{t('saved', 'economizado')}</li>
          <li data-tone="even">{t('maybe, or with a catch', 'talvez, ou com um porém')}</li>
          <li data-tone="bad">{t('lost, or on top', 'perdido, ou a mais')}</li>
        </ul>
        {started && (
          <p className="gn-started">
            <Coded>{STARTED[language]}</Coded>
          </p>
        )}
      </header>
      <section className="gn-group" data-group="called" aria-labelledby="gn-called">
        <Head id="called" />
        <ul className="gn-ways">
          {called.map((one) => (
            <Line key={one.id} of={one} most={WHOLE} />
          ))}
        </ul>
      </section>
      {start && <LightStart of={start} />}
      <section className="gn-group" data-group="own" aria-labelledby="gn-own">
        <Head id="own" />
        <ul className="gn-ways">
          {first.map((one) => (
            <Kind key={one.id} of={one} />
          ))}
        </ul>
        {rest.length > 0 && (
          <Fold
            title={t(
              `${int(language, rest.length)} more short forms`,
              `Mais ${int(language, rest.length)} formas curtas`,
            )}
          >
            <ul className="gn-ways">
              {rest.map((one) => (
                <Kind key={one.id} of={one} />
              ))}
            </ul>
          </Fold>
        )}
        {refused && <p className="gn-foot">{refused[language]}</p>}
        <p className="gn-foot">
          {t(
            'By our estimate, the forms for find, ls, git diff, git show and git blame take almost nothing off the price of a whole job. The newer ones have no estimate. ',
            'Pela nossa estimativa, as formas para find, ls, git diff, git show e git blame quase não mudam o preço de uma tarefa inteira. As mais novas não têm estimativa. ',
          )}
          <a href={`${COUNTS}#in-a-whole-job`}>{t('How we estimated', 'Como estimamos')}</a>
        </p>
      </section>
      <section className="gn-group" data-group="alone" aria-labelledby="gn-alone">
        <Head id="alone" />
        <ul className="gn-ways">
          {alone.map((one) => (
            <Line key={one.id} of={one} most={most} />
          ))}
        </ul>
        {further.length > 0 && (
          <Fold
            title={t(
              `${int(language, further.length)} more that did not win`,
              `Mais ${int(language, further.length)} que não ganharam`,
            )}
          >
            <ul className="gn-ways">
              {further.map((one) => (
                <Line key={one.id} of={one} most={most} />
              ))}
            </ul>
          </Fold>
        )}
        <p className="gn-foot">
          <Link to={`${path(partPath('calls'))}#${CARD}`}>
            {t(
              `All ${int(language, all)} calls that we looked at, each with its reason`,
              `As ${int(language, all)} chamadas que olhamos, cada uma com o motivo`,
            )}
          </Link>
        </p>
      </section>
    </section>
  )
}
