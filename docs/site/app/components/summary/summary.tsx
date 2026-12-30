import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { decisionWords, firstPartWords } from '../../../src/data/first-part.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { isSmallLoss } from '../../../src/data/loss.ts'
import type { Answer as Verdict } from '../../../src/data/scorecard.ts'
import { isStrict, toneOf, type Tone } from '../../../src/data/tone.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { Badge } from '../../kit/marks.tsx'
import { Button } from '../../kit/button.tsx'
import { CommandLine } from '../../figures/code.tsx'
import { Fold } from '../../figures/fold.tsx'
import { Mark, State, Words as Coloured } from '../../figures/state.tsx'
import { whenSeen } from '../../figures/motion.tsx'
import { vars } from '../../kit/cx.ts'
import { Five } from '../five/five.tsx'
import { VERDICT_TONES, verdictWords } from '../five/words.ts'
import { Gauge } from '../gauge.tsx'
import { Finding, lower } from '../score/answer.tsx'
import { againstWords, isOpen, lossWords, MAY_BE_CHANCE, sentenceOf } from '../score/words.ts'
import { OwnRule } from '../score/own-rule.tsx'
import { Stated } from '../score/stated.tsx'
import { Tested } from '../score/tested.tsx'
import { useLanguage } from '../use-language.ts'
import { toneOfLeave, type Advice } from './advice.ts'
import type { Digest, Jobs, NamedWay, Said, Side, Text, Wrongs } from './data.server.ts'
import { endsOf, FEW } from './ends.ts'
import { Roll, type RollClay } from '../roll.tsx'
import { RightJobs } from './right.tsx'
import type { Point } from './strip.ts'
import { CLAY, shadeOf } from './ways.ts'
import { Tile } from './tile.tsx'
import {
  eachWords,
  earlyWords,
  factsOf,
  fewerWords,
  leaveParts,
  openParts,
  movedWords,
  payParts,
  sayIn,
  signed,
  type Part,
} from './words.ts'
import './summary.css'

/** What one test answers: the verdict, its one number and how far the recording is. */
function luckWords(language: LanguageId, { p, questions, answered }: NonNullable<Verdict['luck']>): string {
  const figure = p.toLocaleString(language, { maximumFractionDigits: 4 })
  const limit = (0.05).toLocaleString(language)
  if (answered)
    return language === 'en'
      ? `Counted together with all ${questions} questions of our table of choices, this test alone could be luck: ${figure}, and our limit is ${limit}. So we asked again with ${int(language, answered.examples)} new files, and there the saving is proven.`
      : `Contando junto com todas as ${questions} perguntas da nossa tabela de escolhas, este teste sozinho podia ser sorte: ${figure}, e o nosso limite é ${limit}. Por isso perguntamos de novo com ${int(language, answered.examples)} arquivos novos, e neles a economia está comprovada.`
  return language === 'en'
    ? `This test by itself shows the saving. Counted together with all ${questions} questions of our table of choices, it could still be luck: ${figure}, and our limit is ${limit}. So the table leaves this way off, and Setsuzoku does not call it yet.`
    : `Este teste sozinho mostra a economia. Contando junto com todas as ${questions} perguntas da nossa tabela de escolhas, ela ainda pode ser sorte: ${figure}, e o nosso limite é ${limit}. Por isso a tabela deixa este jeito desligado, e o Setsuzoku ainda não o usa.`
}

function Answer({ said, name }: { said: Said; name?: string }) {
  const { t, language, path } = useLanguage()
  const { answer, first, unused } = said
  const of = ({ wrong, all }: Wrongs) => `${int(language, wrong)} ${t('of', 'de')} ${int(language, all)}`
  const label = name && (
    <>
      <Link to={path(said.href)}>{name}</Link>:{' '}
    </>
  )
  if (unused)
    return (
      <p>
        {label}
        <State is="none">{t('No result about the tool', 'Sem resultado sobre a ferramenta')}</State>{' '}
        <small>{unused[language]}</small>
      </p>
    )
  if (!answer) return null
  if (said.sought)
    return (
      <p>
        {label}
        {said.sought.title[language]}
        <small>
          <Tested score={said} />
        </small>
        {said.sought.more.map((more) => (
          <small key={more.en}>{more[language]}</small>
        ))}
      </p>
    )
  const words = sentenceOf(language, answer, said.kept[language])
  return (
    <p>
      {label}
      <Stated answer={answer} />
      <span className="y-read">:</span>{' '}
      <Finding answer={answer} said={{ ...words, before: lower(words.before) }} />
      {first && <Badge>{(isOpen(answer) ? decisionWords : firstPartWords)(language, first)}</Badge>}
      <small>
        <Tested score={said} />
      </small>
      {answer.because && <small>{answer.because[language]}</small>}
      {isStrict(answer) && (
        <small>
          <OwnRule />
        </small>
      )}
      {answer.luck && toneOf(answer).tone === 'good' && <small>{luckWords(language, answer.luck)}</small>}
      {said.over && !answer.luck && (
        <small>
          {t(
            'Proven cheaper than the simpler ways, too: ',
            'Também sai mais barato que os jeitos mais simples, com prova: ',
          )}
          {said.over
            .map(({ name: way, change }) =>
              t(
                `${signed(language, change).slice(1)} less than ${way.en}`,
                `${signed(language, change).slice(1)} menos que ${way['pt-br']}`,
              ),
            )
            .join(', ')}
          .
        </small>
      )}
      {said.weak && (
        <small className="y-weak">
          <State is="even">{t('A weakness', 'Um ponto fraco')}</State>{' '}
          {t(
            `Beside the right value, ${of(said.weak.own)} answers also said something false, by the AI models that read them blind. Without the tool it was ${of(said.weak.without)}. We saw this afterwards and had not asked for it, so it proves nothing yet.`,
            `Ao lado do valor certo, ${of(said.weak.own)} respostas também disseram algo falso, segundo os modelos de IA que leram sem saber o lado. Sem a ferramenta foi ${of(said.weak.without)}. Vimos isso depois e não tínhamos perguntado antes, então ainda não comprova nada.`,
          )}
        </small>
      )}
    </p>
  )
}

/** One line of the page: what it is on the left, how it looks in the middle, its one number at the end. */
function Row({
  sign,
  name,
  facts,
  missing,
  figure,
  tone,
  leads,
  children,
}: {
  sign?: ReactNode
  name: ReactNode
  facts?: ReactNode
  /** The named things that are gone from the text although the jobs came out right. */
  missing?: string
  figure?: ReactNode
  tone?: Tone
  /** The link in the name covers the whole line. */
  leads?: boolean
  children: ReactNode
}) {
  const { t } = useLanguage()
  return (
    <li className="y-row" data-leads={leads || undefined}>
      <div className="y-name">
        {sign}
        <div>
          {name}
          <span className="y-read">:</span>
        </div>
      </div>
      {figure !== undefined && (
        <p className="y-figure" data-tone={tone}>
          {figure}
          <span className="y-read">;</span>
        </p>
      )}
      <div className="y-look">
        {children}
        {facts}
        {missing && (
          <p className="y-missing">
            <Mark is="even" />
            <span>
              {t('Missing:', 'Faltam:')} {missing}
            </span>
          </p>
        )}
      </div>
    </li>
  )
}

/** How far a price or a length went, with the word for it, on the colour of the result. */
function Moved({ change, whole, tone }: { change: number; whole: boolean; tone?: Tone }) {
  const { language } = useLanguage()
  const words = movedWords(language, whole, change)
  const size = signed(language, change).slice(1)
  return <State is={tone ?? 'even'}>{Math.abs(change) < 0.05 ? words : `${size} ${words}`}</State>
}

/** A roll whose end can be read against the line of nothing installed. `most` is the longest roll beside it. */
function Length({ of, most, clay, line }: { of: number; most: number; clay: RollClay; line?: boolean }) {
  return (
    <span className="y-bar" data-line={line || undefined} style={vars({ '--line-at': 100 / most })}>
      <Roll share={of / most} clay={clay} />
    </span>
  )
}

/** Why the price of a way has another colour than its number alone would have. */
function reasonOfWay(language: LanguageId, way: NamedWay, { list }: Side): string | undefined {
  const { change, fewer, missing, right, role } = way
  const tone = shadeOf(way)
  const base = list.find((one) => one.role === 'nothing')?.right
  if (role === 'nothing' || fewer !== undefined || missing || isSlight(change)) return undefined
  if (tone === 'bad' && change < 0 && right && base) return againstWords(language, right.passed, base.passed)
  return tone === 'even' ? MAY_BE_CHANCE[language] : undefined
}

function WayRow({ way, side, most, tool }: { way: NamedWay; side: Side; most: number; tool: string }) {
  const { t, language } = useLanguage()
  const { role, change, fewer } = way
  const tone = shadeOf(way)
  const why = reasonOfWay(language, way, side)
  return (
    <Row
      sign={<Tile role={role} tool={tool} />}
      name={
        <>
          <b data-role={role}>{way.name[language]}</b>
          {side.winner === way.arm && (
            <span className="y-wins">
              <Gauge at={118} />
              <State is={tone === 'even' ? 'even' : 'good'}>{t('pays most', 'compensa mais')}</State>
            </span>
          )}
          {way.note && <small>{way.note[language]}</small>}
          {role === 'idle' && (
            <small>
              {tone === 'good' || tone === 'bad'
                ? t('what the text of an add-on costs by itself', 'quanto custa só o texto de um complemento')
                : t('shows how much is chance', 'mostra quanto é acaso')}
            </small>
          )}
        </>
      }
      facts={
        <p className="y-facts">
          {factsOf(language, way, side).map((fact, index) =>
            fewer !== undefined && index === 0 ? (
              <span key={fact} data-tone="bad">
                <Mark is="bad" />
                {fact}
              </span>
            ) : (
              <span key={fact}>{fact}</span>
            ),
          )}
          {side.whole && <span className="y-each">{eachWords(language, way.each)}</span>}
        </p>
      }
      missing={way.missing?.[language]}
      tone={tone}
      figure={
        role === 'nothing' ? (
          <small>{t('we compare with this', 'comparamos com isto')}</small>
        ) : (
          <>
            <Moved change={change} whole={side.whole} tone={tone} />
            {fewer !== undefined && <State is="bad">{fewerWords(language, fewer, side.whole)}</State>}
            {why && <small>{why}</small>}
          </>
        )
      }
    >
      <Length of={way.share} most={most} clay={CLAY[role]} line />
    </Row>
  )
}

/** The ways that did the same jobs, side by side, the one that takes least first. */
function Ways({
  side,
  named,
  explained,
  tool,
}: {
  side: Side
  named: boolean
  explained: boolean
  tool: string
}) {
  const { t, language } = useLanguage()
  const most = Math.max(...side.list.map((way) => way.share))
  return (
    <div className="y-ways">
      <div className="y-note">
        {named && <h3>{side.name[language]}</h3>}
        {explained && (
          <span>
            {side.whole
              ? t('The price of all jobs together.', 'O preço de todas as tarefas juntas.')
              : t('The length of all texts together.', 'O tamanho de todos os textos juntos.')}{' '}
            {t('The dotted line is nothing installed.', 'A linha pontilhada é sem instalar nada.')}
          </span>
        )}
        {!side.winner && (
          <State is="even">
            {side.open
              ? t('No clear winner yet', 'Ainda sem vencedor claro')
              : t('No clear winner', 'Sem vencedor claro')}
          </State>
        )}
      </div>
      <ul className="y-list">
        {side.list.map((way) => (
          <WayRow key={way.arm} way={way} side={side} most={most} tool={tool} />
        ))}
      </ul>
    </div>
  )
}

function End({ point, label }: { point: Point; label: string }) {
  const { language } = useLanguage()
  return (
    <span>
      {label}: <b>{point.name[language]}</b> {signed(language, point.change)}
    </span>
  )
}

/** One dot for each job, on the side where its price went, and the typical job as a longer mark. */
function StripRow({ jobs }: { jobs: Jobs }) {
  const { t, language, path } = useLanguage()
  const { strip, tone, typical, count, ends } = jobs
  const typicalSaid =
    typical === undefined
      ? undefined
      : t(`typical job ${signed(language, typical)}`, `tarefa típica ${signed(language, typical)}`)
  return (
    <Row
      leads
      name={
        <>
          <Link to={path(jobs.href)}>{jobs.name[language]}</Link>
          <small>
            {t(`${int(language, count)} jobs`, `${int(language, count)} tarefas`)}
            {jobs.model && `, ${jobs.model}`}
          </small>
        </>
      }
    >
      <div
        className="y-strip"
        role="img"
        aria-label={t(
          `${count} jobs by how far their price moved${typicalSaid ? `, ${typicalSaid}` : ''}`,
          `${count} tarefas pela mudança do preço${typicalSaid ? `, ${typicalSaid}` : ''}`,
        )}
        style={vars({ '--tallest': strip.tallest })}
        ref={whenSeen}
      >
        {strip.dots.map(({ x, row, tone: own }) => (
          <i key={`${x} ${row}`} data-tone={own ?? 'even'} style={vars({ '--x': `${x}%`, '--row': row })} />
        ))}
        {strip.typical !== undefined && (
          <span className="y-typical" data-tone={tone} style={vars({ '--x': `${strip.typical}%` })}>
            <span data-side={strip.typical > 60 ? 'left' : undefined}>{typicalSaid}</span>
          </span>
        )}
      </div>
      <p className="y-axis">
        <small aria-hidden="true">{t('cheaper', 'mais barata')}</small>
        <small aria-hidden="true">{t('same price', 'mesmo preço')}</small>
        <small aria-hidden="true">{t('more expensive', 'mais cara')}</small>
        {ends && (
          <>
            <End point={ends[0]} label={t('Best', 'Melhor')} />{' '}
            <End point={ends[1]} label={t('Worst', 'Pior')} />
          </>
        )}
      </p>
    </Row>
  )
}

/** One test of what there is to read: how much of the text is left, and what got lost. */
function TextRow({ text, place }: { text: Text; place?: string }) {
  const { t, language, path } = useLanguage()
  const { change, lost, command } = text
  const tone = text.tone === 'good' && lost > 0 ? 'even' : text.tone
  const loss = lossWords(language, lost, text.kept[language])
  const state = lost === 0 ? 'good' : isSmallLoss(lost) ? 'even' : 'bad'
  const most = Math.max(100, 100 + change)
  return (
    <Row
      leads
      name={
        <>
          <Link to={path(text.href)}>
            {command ? <CommandLine of={command} prompt={false} /> : text.name[language]}
          </Link>
          {place && <small>{place}</small>}
        </>
      }
      facts={
        <p className="y-loss" data-tone={state}>
          <Mark is={state} />
          <span>{lost === 0 ? t('nothing lost', 'nada se perde') : loss.short}</span>
        </p>
      }
      tone={tone}
      figure={<Moved change={change} whole={false} tone={tone} />}
    >
      <Length of={100 + change} most={most} clay={CLAY.tool} line={most > 100} />
    </Row>
  )
}

/** The way to all tests, in words that say how many there are; nothing while each of them stands on the page. */
const restWords = (language: LanguageId, commands: number, texts: number): string | undefined => {
  if (commands <= FEW && texts <= FEW) return undefined
  const t = sayIn(language)
  const parts = [
    ...(commands > 0 ? [t(`${commands} commands`, `${commands} comandos`)] : []),
    ...(texts > 0 ? [t(`${texts} text tests`, `${texts} testes de texto`)] : []),
  ]
  return t(`All ${parts.join(' and ')}`, `Todos os ${parts.join(' e ')}`)
}

function Tests({ digest }: { digest: Digest }) {
  const { t, language, path } = useLanguage()
  const { jobs, texts, commands } = digest
  const all = path(`/${digest.suite}/${digest.tool}/tests`)
  const rest = restWords(language, commands.length, texts.length)
  const places = commands.length > FEW ? [t('the best', 'o melhor'), t('the worst', 'o pior')] : []
  if (jobs.length + texts.length + commands.length === 0) return null
  return (
    <section className="y-block k-card" aria-labelledby="y-tests">
      <h2 id="y-tests">
        {digest.plain
          ? t('What changes in the price', 'O que muda no preço')
          : t('The tests in short', 'Os testes em resumo')}
      </h2>
      {jobs.length > 0 && (
        <ul className="y-list">
          {jobs.map((one) => (
            <StripRow key={one.id} jobs={one} />
          ))}
        </ul>
      )}
      {texts.length + commands.length > 0 && (
        <div className="y-group">
          <h3>{t('What is left to read, without an AI', 'O que sobra para ler, sem IA')}</h3>
          <ul className="y-list" data-thin="">
            {endsOf(commands).map((text, index) => (
              <TextRow key={text.id} text={text} place={places[index]} />
            ))}
            {endsOf(texts).map((text) => (
              <TextRow key={text.id} text={text} />
            ))}
          </ul>
          {rest && (
            <Link className="y-more" to={all}>
              {rest}
            </Link>
          )}
        </div>
      )}
    </section>
  )
}

const Sentence = ({ parts }: { parts: Part[] }) =>
  parts.map(({ text, is }, index) =>
    is === 'typed' ? (
      <code key={index}>{text}</code>
    ) : is === 'done' ? (
      <b key={index}>{text}</b>
    ) : is ? (
      <Coloured key={index} is={is}>
        {text}
      </Coloured>
    ) : (
      text
    ),
  )

/** At most two lines, both worked out from the results: when to use the tool and when to leave it. */
function When({ advice, name, luck }: { advice: Advice; name: string; luck: boolean }) {
  const { t, language } = useLanguage()
  const { use, open, leave, early } = advice
  if (!use && !open && !leave && !early) return null
  return (
    <section className="y-block k-card" aria-labelledby="y-when">
      <h2 id="y-when">{t('When to use it', 'Quando usar')}</h2>
      <ul className="y-when">
        {use && (
          <li data-tone={use.first ? undefined : 'good'}>
            {use.first ? (
              <Mark is="even" share={{ part: use.first.pairs / use.first.of }} />
            ) : (
              <Mark is="good" />
            )}
            <p>
              <Sentence parts={payParts(language, use)} />
              {luck &&
                t(
                  ' With a catch: with all questions counted together it could still be luck.',
                  ' Com ressalva: contando todas as perguntas juntas, ainda pode ser sorte.',
                )}
            </p>
          </li>
        )}
        {open && (
          <li>
            <Mark is="even" />
            <p>
              <Sentence parts={openParts(language, open)} />
            </p>
          </li>
        )}
        {leave && (
          <li data-tone={toneOfLeave(leave)}>
            <Mark is={toneOfLeave(leave)} />
            <p>
              <Sentence parts={leaveParts(language, leave, name)} />
            </p>
          </li>
        )}
        {early && (
          <li>
            <Mark is="even" share={{ part: early.pairs / early.of }} />
            <p>{earlyWords(language, early)}</p>
          </li>
        )}
      </ul>
    </section>
  )
}

/** The numbers of the first test side by side; those of its other leading tests are one click away. */
function Fives({ fives, name, answers }: Pick<Digest, 'fives' | 'name' | 'answers'>) {
  const { t, language } = useLanguage()
  const [first, ...others] = fives
  if (!first) return null
  const above = answers.find(({ id }) => id === first.id)?.answer
  const said = toneOf(above).tone === VERDICT_TONES[first.five.verdict]
  const named = others.length > 0 ? first.name[language] : undefined
  const together =
    above && !said
      ? named
        ? t(`${named}, all numbers together`, `${named}, todos os números juntos`)
        : t('All numbers together', 'Todos os números juntos')
      : named
  return (
    <div className="y-fives">
      <Five of={first.five} name={name} lead={together} said={said} />
      {others.map(({ id, name: test, five }) => (
        <Fold
          key={id}
          title={test[language]}
          side={<State is={VERDICT_TONES[five.verdict]}>{verdictWords(language, five, name)}</State>}
        >
          <Five of={five} name={name} />
        </Fold>
      ))}
    </div>
  )
}

/** A tool in one look: what it answers, what pays most, its tests in short and when to use it. The tests prove it. */
export function Summary({
  digest,
  children,
  today,
  example,
}: {
  digest: Digest
  /** What the tool is today, directly under the head of the page, before the answers. */
  today?: ReactNode
  children?: ReactNode
  /** One recorded text without and with the tool, after what pays most. */
  example?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const { answers, sides, plain, together } = digest
  const [lead, ...others] = answers
  return (
    <div className="y-page">
      {today}
      <div className="y-answer">
        {together && (
          <>
            <p>{together.title[language]}</p>
            {together.more.map((more) => (
              <p key={more.en} className="yr-more">
                {more[language]} <a href={together.page}>{t('The whole result', 'O resultado inteiro')}</a>
              </p>
            ))}
          </>
        )}
        {plain ? (
          <>
            <p>{plain.title[language]}</p>
            {plain.more.map((more) => (
              <p key={more.en} className="yr-more">
                {more[language]}
              </p>
            ))}
          </>
        ) : (
          <>
            {lead && <Answer said={lead} name={today ? lead.name[language] : undefined} />}
            {others.map((one) => (
              <Answer key={one.id} said={one} name={one.name[language]} />
            ))}
          </>
        )}
      </div>
      <Fives fives={digest.fives} name={digest.name} answers={answers} />
      {children}
      {plain && <RightJobs tests={plain.tests} tool={digest.tool} />}
      {!plain && sides.length > 0 && (
        <section className="y-block k-card" aria-labelledby="y-ways">
          <h2 id="y-ways">{t('What pays most', 'O que compensa mais')}</h2>
          {sides.map((side, index) => (
            <Ways
              key={side.id}
              side={side}
              named={sides.length > 1}
              explained={side.whole !== sides[index - 1]?.whole}
              tool={digest.tool}
            />
          ))}
        </section>
      )}
      {example}
      <Tests digest={digest} />
      <div className="y-last">
        <When
          advice={digest.advice}
          name={digest.name}
          luck={answers.some(({ answer }) => answer?.luck && !answer.luck.answered)}
        />
        <Button icon="list-checks" href={path(`/${digest.suite}/${digest.tool}/tests`)}>
          {t('See all tests', 'Ver todos os testes')}
        </Button>
      </div>
    </div>
  )
}
