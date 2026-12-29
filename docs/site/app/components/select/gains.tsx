import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { PROGRAM, PROGRAM_ID } from '../../../src/data/program.ts'
import type { StartChange } from '../../../src/data/start-prices.ts'
import type { Words } from '../../../src/data/status.ts'
import { decimal, int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { Fold, ProgramMark, State, type Tone } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { ToolIcon } from '../bench.tsx'
import { COUNTS } from '../flavors/rows.ts'
import { Command } from '../how/command.tsx'
import { againstWords, share } from '../score/words.ts'
import { GONE } from '../start/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Called, Gains as All, LightStart as Light, Own, Side, When as Whose } from './gains.server.ts'
import { Coded } from './line.tsx'
import { Named } from './parts.tsx'
import type { Part } from './verdicts.server.ts'
import { CARD, MAYBE_LUCK, partPath, rightWords } from './words.ts'
import './gains.css'

const WHOLE = 100

const HOW: Record<Whose['how'], Words> = {
  on: { en: 'On by itself', 'pt-br': 'Liga sozinho' },
  start: { en: `\`${PROGRAM_ID} start\` turns it on`, 'pt-br': `O \`${PROGRAM_ID} start\` liga` },
  asks: { en: 'Asks you first: loses some', 'pt-br': 'Pergunta antes: perde algo' },
  switch: { en: 'You switch it on', 'pt-br': 'Você liga' },
}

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

/** A whole as a row of fine lines: grey is as normal, the coloured end is what is saved, lost or comes on top. */
function Strip({ part, tone, most = WHOLE }: { part: Part; tone: Tone; most?: number }) {
  const [same, end] = [Math.min(part.is, WHOLE), Math.max(part.is, WHOLE)]
  return (
    <i
      className="gn-strip"
      data-tone={part.of === 'text' ? 'bad' : tone}
      style={vars({ '--same': same / most, '--end': end / most })}
      aria-hidden="true"
    />
  )
}

/** Who starts it, and the version that has it. */
function When({ of: { how, version, out } }: { of: Whose }) {
  const { t, language } = useLanguage()
  return (
    <span className="gn-when">
      <b>
        <Coded>{HOW[how][language]}</Coded>
      </b>{' '}
      <small>
        {out
          ? t(`${version}, out now`, `${version}, já disponível`)
          : t(`${version}, the next version`, `${version}, a próxima versão`)}
      </small>
    </span>
  )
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

/** One tool with one result, and behind a click why, how many jobs were right and the test. */
function Line({ of, most }: { of: Called; most?: number }) {
  const { t, language, path } = useLanguage()
  const { name, tool, ours, at, tone, badge, part, said, right, when, chance, test } = of
  const luck = right && tone !== 'bad' && right.with < right.without
  return (
    <li>
      <Fold
        title={
          <span className="gn-line">
            <Named name={name} tool={tool} ours={ours} />{' '}
            <span className="gn-result">
              <State is={tone}>{badge[language]}</State>
              {chance && <small> {t('may be chance', 'pode ser acaso')}</small>}
            </span>{' '}
            {part && <Strip part={part} tone={tone} most={most} />}
            {(at || when) && (
              <span className="gn-under">
                {when && <When of={when} />}
                {at && <small> {at[language]}</small>}
              </span>
            )}
          </span>
        }
      >
        <Sentences of={said}>
          {right && (
            <p>
              {rightWords(language, right)}
              {luck && ` ${MAYBE_LUCK[language]}`}
            </p>
          )}
          {test && (
            <Link to={path(test.href)}>
              {t('The test', 'O teste')}: {test.name[language]}
            </Link>
          )}
        </Sentences>
      </Fold>
    </li>
  )
}

/** What one way did with the text: the picture, the result and a few quiet words. */
function Cell({ of }: { of: Side }) {
  const { t, language } = useLanguage()
  const { name, tool, tone, badge, part, notes } = of
  return (
    <span className="gn-cell">
      {part && <Strip part={part} tone={tone} />}
      <span className="gn-who">
        {tool && <ToolIcon tool={tool} />}
        {name ? <b>{name[language]}</b> : <b className="gn-ours">{t('Ours', 'A nossa')}</b>}{' '}
        <State is={tone}>{badge[language]}</State>
      </span>{' '}
      <small>
        {notes.map((one) => (
          <span key={one.en}>{one[language]} </span>
        ))}
      </small>
    </span>
  )
}

/** One kind of work: what the other tools did, what ours does, and who starts it. */
function Row({ of }: { of: Own }) {
  const { t, language, path } = useLanguage()
  const { name, typed, others, own, when, said, links, way } = of
  return (
    <li>
      <Fold
        title={
          <span className="gn-row">
            <span className="gn-work">
              <b>{name[language]}</b> {typed && <code>{typed}</code>}
            </span>{' '}
            <span className="gn-others">
              {others.map((one) => (
                <Cell key={one.name?.en ?? ''} of={one} />
              ))}
              {others.length === 0 && (
                <small>{t('No other tool tested', 'Nenhuma outra ferramenta testada')}</small>
              )}
            </span>{' '}
            <Cell of={own} /> <When of={when} />
          </span>
        }
      >
        <Sentences of={said}>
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
      </Fold>
    </li>
  )
}

const rangeOf = (language: LanguageId, { range: [low, high] }: StartChange): string => {
  const [least, most] = [-high, -low].map((value) => decimal(language, value))
  return language === 'en' ? `${least}% to ${most}%` : `${least}% a ${most}%`
}

/** What a start takes off the price; a calculated one is said without a digit that nobody measured. */
function savedBy(language: LanguageId, { change, range, calculated }: StartChange): string {
  if (range[1] >= 0) return language === 'en' ? 'no clear difference' : 'sem diferença clara'
  const size = calculated ? `${int(language, Math.abs(change))}%` : share(language, change)
  if (language === 'en') return `${calculated ? 'about ' : ''}${size} cheaper`
  return `${calculated ? 'cerca de ' : ''}${size} mais barato`
}

const STARTS: { id: 'alone' | 'soon' | 'stored'; name: Words; note?: Words }[] = [
  { id: 'alone', name: { en: 'A session on its own', 'pt-br': 'Uma sessão sozinha' } },
  { id: 'soon', name: { en: 'Right after another one', 'pt-br': 'Logo depois de outra' } },
  {
    id: 'stored',
    name: { en: 'All of the start already stored', 'pt-br': 'O começo todo já guardado' },
    note: { en: 'calculated', 'pt-br': 'calculado' },
  },
]

/** The start of every session with less in it: a choice of the person, with its three prices. */
function LightStart({ of }: { of: Light }) {
  const { t, language, path } = useLanguage()
  const { prices, right, when, way, four, again, href, gone } = of
  const [without, own] = right
  const count = (value: number) => int(language, value)
  return (
    <section className="k-card gn-start" aria-labelledby="gn-start">
      <div>
        <h3 id="gn-start">
          {t('The widest gain: a lighter start', 'O ganho mais amplo: começar mais leve')}
        </h3>
        <p>
          {t(
            'Every session begins with a long list of tools and skills. This one leaves out four tools and shortens the skills.',
            'Toda sessão começa com uma longa lista de ferramentas e skills. Esta deixa quatro ferramentas de fora e encurta as skills.',
          )}
        </p>
        <p>
          {t(
            `Right jobs: ${count(own.passed)} of ${count(own.total)}, against ${count(without.passed)} without it.`,
            `Tarefas certas: ${count(own.passed)} de ${count(own.total)}, contra ${count(without.passed)} sem isso.`,
          )}{' '}
          {t('Claude may miss a skill.', 'O Claude pode deixar passar uma skill.')}
        </p>
        {again && (
          <p>
            {t(
              `A second test with ${count(again.prices.jobs)} new jobs: ${savedBy('en', again.prices.alone)} on its own, ${savedBy('en', again.prices.soon)} right after another session, and ${savedBy('en', again.prices.stored)} with all of the start stored. Right jobs: ${count(again.right[1].passed)} of ${count(again.right[1].total)}, against ${count(again.right[0].passed)}. So it stays off.`,
              `Um segundo teste com ${count(again.prices.jobs)} tarefas novas: ${savedBy('pt-br', again.prices.alone)} numa sessão sozinha, ${savedBy('pt-br', again.prices.soon)} logo depois de outra e ${savedBy('pt-br', again.prices.stored)} com o começo todo guardado. Tarefas certas: ${count(again.right[1].passed)} de ${count(again.right[1].total)}, contra ${count(again.right[0].passed)}. Por isso fica desligado.`,
            )}{' '}
            <Link to={path(again.href)}>{t('The second test', 'O segundo teste')}</Link>
          </p>
        )}
        <When of={when} />
      </div>
      <ul>
        {STARTS.map(({ id, name, note }) => (
          <li key={id} className="gn-line">
            <span>
              {name[language]}
              {note && <small> {note[language]}</small>}
            </span>{' '}
            <span className="gn-result">
              <State is="even">{savedBy(language, prices[id])}</State>{' '}
              {own.passed < without.passed && (
                <small>{againstWords(language, own.passed, without.passed)}</small>
              )}
            </span>{' '}
            <Strip part={{ of: 'price', is: WHOLE + prices[id].change }} tone="even" />
          </li>
        ))}
      </ul>
      <div className="gn-more">
        <Fold title={t('How to use it, and how we counted', 'Como usar, e como contamos')}>
          <div className="ren-why">
            <Command
              label={t(
                'Switch it on, then start Claude Code with it',
                'Ligue e comece o Claude Code com ele',
              )}
              text={`${PROGRAM_ID} switch ${way} on && ${PROGRAM_ID} claude`}
            />
            <p>
              {t(
                `${count(prices.jobs)} jobs in ${count(prices.projects)} projects. The 95% ranges of the saving: ${rangeOf(language, prices.alone)} for a session on its own, ${rangeOf(language, prices.soon)} right after another one, and ${rangeOf(language, prices.stored)} with all of the start stored. No session ran like the last one: we calculated it.`,
                `${count(prices.jobs)} tarefas em ${count(prices.projects)} projetos. As faixas de 95% da economia: ${rangeOf(language, prices.alone)} numa sessão sozinha, ${rangeOf(language, prices.soon)} logo depois de outra e ${rangeOf(language, prices.stored)} com o começo todo guardado. Nenhuma sessão rodou como a última: nós calculamos.`,
              )}
            </p>
            <p className="gn-links">
              <Link to={path(href)}>{t('The test', 'O teste')}</Link>
              <a href={COUNTED}>{t('How we counted', 'Como contamos')}</a>
            </p>
          </div>
        </Fold>
        {four && (
          <Fold
            title={t(
              'Only four tools: saves more, takes more away',
              'Só quatro ferramentas: economiza mais, tira mais',
            )}
          >
            <div className="ren-why">
              <p>
                {t(
                  `${savedBy('en', four.prices.alone)} on its own, ${savedBy('en', four.prices.soon)} right after another session, and ${savedBy('en', four.prices.stored)} with all of the start stored. Right jobs: ${count(four.right[1].passed)} of ${count(four.right[1].total)}, against ${count(four.right[0].passed)}.`,
                  `${savedBy('pt-br', four.prices.alone)} numa sessão sozinha, ${savedBy('pt-br', four.prices.soon)} logo depois de outra e ${savedBy('pt-br', four.prices.stored)} com o começo todo guardado. Tarefas certas: ${count(four.right[1].passed)} de ${count(four.right[1].total)}, contra ${count(four.right[0].passed)}.`,
                )}
              </p>
              <p>{t('What you give up:', 'Do que você abre mão:')}</p>
              <ul className="gn-gone">
                {GONE.map((one) => (
                  <li key={one.en}>{one[language]}</li>
                ))}
              </ul>
              <a href={gone}>{t('The whole list', 'A lista completa')}</a>
              <When of={four.when} />
            </div>
          </Fold>
        )}
      </div>
    </section>
  )
}

const COUNTED =
  'https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/TOKENS-AND-PRICE.md#what-a-smaller-start-saves'

function Head({ id }: { id: keyof typeof GROUPS }) {
  const { language } = useLanguage()
  const { name, why } = GROUPS[id]
  return (
    <div className="gn-head">
      <ProgramMark />
      <h3 id={`gn-${id}`}>{name[language]}</h3>
      <p>{why[language]}</p>
    </div>
  )
}

/** The forms that people know first, in this order; the others stand behind one click. */
const KNOWN = ['grep', 'find', 'ls', 'git diff', 'git log', 'several commands', 'json', 'pasted log']

/** The answer of the page: where a tool wins, where ours does the work, and where nothing is called. */
export function Gains({ of, all }: { of: All; all: number }) {
  const { t, language, path } = useLanguage()
  const { called, own, alone, further, start, refused } = of
  const first = KNOWN.flatMap((id) => own.find((one) => one.id === id) ?? [])
  const rest = own.filter((one) => !KNOWN.includes(one.id))
  const most = Math.max(WHOLE, ...[...alone, ...further].map(({ part }) => part?.is ?? 0))
  return (
    <section className="gn" aria-labelledby="gn">
      <header>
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
      </header>
      <section className="k-card" data-group="called" aria-labelledby="gn-called">
        <Head id="called" />
        <ul>
          {called.map((one) => (
            <Line key={one.id} of={one} />
          ))}
        </ul>
      </section>
      {start && <LightStart of={start} />}
      <section className="k-card" data-group="own" aria-labelledby="gn-own">
        <Head id="own" />
        <p className="gn-row gn-names" aria-hidden="true">
          <span>{t('The work', 'O trabalho')}</span>
          <span>{t('Another tool', 'Outra ferramenta')}</span>
          <span>{t('Ours', 'A nossa')}</span>
          <span>{t(`In ${PROGRAM}`, `No ${PROGRAM}`)}</span>
        </p>
        <ul>
          {first.map((one) => (
            <Row key={one.id} of={one} />
          ))}
        </ul>
        {rest.length > 0 && (
          <Fold
            title={t(
              `${int(language, rest.length)} more short forms`,
              `Mais ${int(language, rest.length)} formas curtas`,
            )}
          >
            <ul>
              {rest.map((one) => (
                <Row key={one.id} of={one} />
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
      <section className="k-card" data-group="alone" aria-labelledby="gn-alone">
        <Head id="alone" />
        <ul className="gn-two">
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
            <ul className="gn-two">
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
