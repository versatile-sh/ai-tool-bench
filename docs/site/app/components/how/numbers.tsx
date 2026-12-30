import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { SITUATION_MEANINGS, type Situation } from '../../../src/data/situation.ts'
import { TONE_MEANINGS, TONES, type Tone } from '../../../src/data/tone.ts'
import { int, percent } from '../../../src/format.ts'
import { Cells, Panel } from '../../figures/panel.tsx'
import { State } from '../../figures/state.tsx'
import { vars } from '../../kit/cx.ts'
import { Facts } from '../../kit/page.tsx'
import '../../kit/styles/stage.css'
import { displayTool } from '../bench.tsx'
import { LABELS } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Change, Numbers as NumbersData } from './how.server.ts'
import { More } from './more.tsx'

type Scale = { from: number; to: number }

const placeOn = ({ from, to }: Scale, value: number): number =>
  Math.round(((value - from) / (to - from)) * 1000) / 10

/** One real result: the typical change as a bead, and the range around it as a roll. */
function Range({ change, scale }: { change: Change; scale: Scale }) {
  const { t, language } = useLanguage()
  const [low, high] = change.range
  const words = {
    improves: t('used less', 'gastou menos'),
    worsens: t('used more', 'gastou mais'),
  }
  const verdict =
    change.verdict === 'improves' || change.verdict === 'worsens' ? words[change.verdict] : undefined
  const tone = change.verdict === 'improves' ? 'good' : change.verdict === 'worsens' ? 'bad' : 'even'
  return (
    <li className="how-range" data-tone={tone}>
      <p>
        <span>
          <b>{displayTool(change.name[language])}</b>
          <small>{t(`against ${change.against.en}`, `contra ${change.against['pt-br']}`)}</small>
        </span>
      </p>
      <div
        className="how-bar"
        style={vars({
          '--low': `${placeOn(scale, low)}%`,
          '--high': `${placeOn(scale, high)}%`,
          '--at': `${placeOn(scale, change.typical)}%`,
        })}
        role="img"
        aria-label={t(
          `${percent(language, change.typical)}, range from ${percent(language, low)} to ${percent(language, high)}`,
          `${percent(language, change.typical)}, faixa de ${percent(language, low)} a ${percent(language, high)}`,
        )}
      >
        <small>{percent(language, low)}</small>
        <i className="k-roll" data-tone="pigment" />
        <b className="k-bead" />
        <small>{percent(language, high)}</small>
      </div>
      <p className="how-verdict">
        <strong>{percent(language, change.typical)}</strong>
        <State is={tone}>{verdict ?? t('may be chance', 'pode ser acaso')}</State>
      </p>
    </li>
  )
}

function Step({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="how-rule">
      <div aria-hidden="true">{children}</div>
      <h3>{title}</h3>
    </div>
  )
}

/** Three jobs, each as its own pair. */
const Pairs = () => (
  <span className="how-pairs">
    {(
      [
        [1, 0.58],
        [0.64, 0.4],
        [0.36, 0.2],
      ] as const
    ).map(([without, own]) => (
      <span key={without} className="k-groove">
        <i className="k-roll" data-tone="block" style={vars({ '--share': without })} />
        <i className="k-roll" data-tone="pigment" style={vars({ '--share': own })} />
      </span>
    ))}
  </span>
)

/** Many changes and the one in their middle. */
const Middle = () => (
  <span className="how-spots k-groove">
    {[0.04, 0.15, 0.24, 0.31, 0.38, 0.52, 0.61, 0.84].map((place) => (
      <i
        key={place}
        className="k-bead"
        data-tone={place === 0.38 ? 'pigment' : undefined}
        style={vars({ '--at': place })}
      />
    ))}
  </span>
)

/** The middle again and again, with other jobs drawn each time. */
const Again = () => (
  <span className="how-again">
    {[0.38, 0.3, 0.46, 0.34].map((place) => (
      <span key={place} className="k-groove">
        <i className="k-bead" data-tone="pigment" style={vars({ '--at': place })} />
      </span>
    ))}
  </span>
)

function Groups({ sizes }: { sizes: number[] }) {
  return (
    <span className="how-groups">
      {sizes.map((size, index) => (
        <span key={index}>
          {Array.from({ length: size }, (_, dot) => (
            <i key={dot} />
          ))}
        </span>
      ))}
    </span>
  )
}

/** What each colour of a result says, by the rule that gives it. */
function Colours() {
  const { t, language } = useLanguage()
  return (
    <Panel as="h2" title={t('What the colours say', 'O que as cores dizem')}>
      <div className="how-told">
        <Facts
          items={([...TONES.slice(0, 1), 'catch', ...TONES.slice(1)] as const).map((tone) => {
            const [name = '', ...rest] = TONE_MEANINGS[tone][language].split(': ')
            const [first = '', ...more] = rest.join(': ')
            return [
              <State key={tone} is={tone === 'catch' ? 'even' : tone}>
                {name}
              </State>,
              first.toUpperCase() + more.join(''),
            ]
          })}
        />
      </div>
    </Panel>
  )
}

/** The labels that need more than a colour, each with the colour that it stands on. */
const TOLD: [situation: Situation, tone: Tone][] = [
  ['no clear difference', 'even'],
  ['probably saves', 'even'],
  ['too few', 'even'],
  ['saves, work open', 'good'],
  ['shorter, whole job open', 'good'],
]

/** What each label of a result says, and the fixed rule behind it. */
function Labels() {
  const { t, language } = useLanguage()
  return (
    <Panel as="h2" title={t('What the labels say', 'O que os rótulos dizem')}>
      <div className="how-told">
        <Facts
          items={TOLD.map(([situation, tone]) => [
            <State key={situation} is={tone}>
              {LABELS[situation][language]}
            </State>,
            SITUATION_MEANINGS[situation][language],
          ])}
        />
      </div>
    </Panel>
  )
}

/** How a difference becomes a verdict: three real ranges on one ruler, and the four steps as drawings. */
export function Numbers({ data }: { data: NumbersData }) {
  const { t, language, path } = useLanguage()
  const { ranges, groups } = data
  const ends = ranges.flatMap(({ range }) => range)
  const scale = { from: Math.min(0, ...ends) - 12, to: Math.max(0, ...ends) + 12 }
  const all = groups.reduce((sum, size) => sum + size, 0)
  const [first] = ranges
  return (
    <>
      {first && (
        <Panel
          as="h2"
          title={t('When is a difference real?', 'Quando uma diferença é de verdade?')}
          actions={
            <Link to={path(first.page)}>
              {t(
                `The same ${int(language, first.items)} files`,
                `Os mesmos ${int(language, first.items)} arquivos`,
              )}
            </Link>
          }
          foot={
            <span>
              {t(
                'Bar: where the true change probably lies. If it touches the middle line, it may be chance.',
                'Barra: onde a mudança verdadeira provavelmente está. Se toca a linha do meio, pode ser acaso.',
              )}
            </span>
          }
        >
          <div className="how-ruler" style={vars({ '--zero': `${placeOn(scale, 0)}%` })}>
            <div className="how-ruler-head" aria-hidden="true">
              <span>{t('fewer tokens', 'menos tokens')}</span>
              <span>{t('more tokens', 'mais tokens')}</span>
            </div>
            <ol>
              {ranges.map((change) => (
                <Range key={`${change.name.en} ${change.against.en}`} change={change} scale={scale} />
              ))}
            </ol>
          </div>
        </Panel>
      )}
      <Colours />
      <Labels />
      <Panel
        foot={
          <>
            <a href={data.links.method}>{t('Every formula', 'Todas as fórmulas')}</a>
            <a href={data.links.intervals}>
              {t('Why this range and not another', 'Por que esta faixa e não outra')}
            </a>
          </>
        }
      >
        <Cells columns={4}>
          <Step title={t('Each job against itself', 'Cada tarefa contra ela mesma')}>
            <Pairs />
          </Step>
          <Step title={t('One typical change', 'Uma mudança típica')}>
            <Middle />
          </Step>
          <Step title={t('How far could it move?', 'Quanto ela poderia variar?')}>
            <Again />
          </Step>
          <Step title={t('Similar jobs count once', 'Tarefas parecidas contam uma vez')}>
            <Groups sizes={groups} />
          </Step>
        </Cells>
        <More title={t('The four steps in words', 'Os quatro passos em palavras')}>
          <ol className="how-words">
            <li>
              {t(
                'With the tool divided by without it. A big job weighs no more than a small one.',
                'Com a ferramenta dividido por sem ela. Uma tarefa grande não pesa mais que uma pequena.',
              )}
            </li>
            <li>
              {t(
                'An average in which half and double cancel out, so one very large change weighs less.',
                'Uma média em que metade e dobro se anulam, para uma mudança muito grande pesar menos.',
              )}
            </li>
            <li>
              {t(
                `We draw the jobs again at random, thousands of times. How far the answer moves is the bar. We also count the jobs that got better and worse: a verdict needs both to agree. Below ${data.fewest} separate jobs there is none, and none for a number that we did not ask about.`,
                `Sorteamos as tarefas de novo, milhares de vezes. O quanto a resposta varia é a barra. Também contamos quantas melhoraram e pioraram: um veredito exige que os dois concordem. Com menos de ${data.fewest} tarefas separadas não há veredito, nem para um número sobre o qual não perguntamos.`,
              )}
            </li>
            <li>
              {t(
                `One test reads ${int(language, all)} web pages from only ${groups.length} sources. If a source suits the tool, all its pages do, so they count as ${groups.length}.`,
                `Um teste lê ${int(language, all)} páginas web de só ${groups.length} fontes. Se uma fonte combina com a ferramenta, todas as páginas dela combinam, então contam como ${groups.length}.`,
              )}
            </li>
          </ol>
        </More>
      </Panel>
    </>
  )
}
