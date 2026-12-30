import { PROGRAM } from '../../../src/data/program.ts'
import type { Tone } from '../../../src/data/tone.ts'
import { State } from '../../figures/state.tsx'
import { playOnce } from '../../kit/play-once.ts'
import { share } from '../score/words.ts'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import type { Whole } from './data.server.ts'
import { AGAIN, FIRST, KINDS, MOVED, TAKES } from './words.ts'
import './whole.css'

const WHOLE = 100

type Price = Whole['price']

/** The two overall numbers side by side: a first session, and one that starts soon after another. */
export function WholeMoments({ of: { id, price, soon }, tone }: { of: Whole; tone: Tone }) {
  const { t, language } = useLanguage()
  const said = ({ change, moved }: Price) =>
    moved === 'open' ? MOVED.open[language] : `${share(language, change)} ${MOVED[moved][language]}`
  const moments = [
    { name: FIRST, about: t('nothing stored yet', 'nada guardado ainda'), of: price },
    { name: AGAIN, about: t('less than an hour later', 'menos de uma hora depois'), of: soon },
  ].flatMap((one) => (one.of ? [{ ...one, of: one.of }] : []))
  return (
    <div className="k-stage whole-moments" ref={playOnce}>
      {moments.map(({ name, about, of }) => (
        <div key={name.en}>
          <h3>
            {name[language]} <small>{about}</small>
          </h3>
          <p className="whole-big">
            <strong>{said(of)}</strong>
          </p>
          <TwoBars
            before={t('Claude Code as it comes', 'Claude Code como vem')}
            after={
              id === 'overall'
                ? t(`with all of ${PROGRAM}`, `com todo o ${PROGRAM}`)
                : t(`with ${PROGRAM}`, `com o ${PROGRAM}`)
            }
            left={WHOLE + of.change}
            tone={of.moved === 'open' ? 'even' : tone}
            most={Math.max(WHOLE, WHOLE + of.change)}
          />
        </div>
      ))}
    </div>
  )
}

const TONES: Record<Price['moved'], Tone> = { less: 'good', more: 'bad', open: 'none' }

/** What each kind of job cost less in the same test, also where nothing was saved. */
export function WholeGains({ of: { id, gains } }: { of: Whole }) {
  const { t, language } = useLanguage()
  if (gains.length === 0) return null
  const cell = (price: Price | undefined) =>
    price && (
      <State is={TONES[price.moved]}>
        {price.moved === 'open'
          ? t('no gain', 'sem ganho')
          : `${share(language, price.change)} ${MOVED[price.moved][language]}`}
      </State>
    )
  return (
    <table className="whole-gains">
      <caption>{t('The gain in each kind of job', 'O ganho em cada trabalho')}</caption>
      <thead>
        <tr>
          <th scope="col">{t('Job', 'Trabalho')}</th>
          <th scope="col">{FIRST[language]}</th>
          <th scope="col">{AGAIN[language]}</th>
        </tr>
      </thead>
      <tbody>
        {gains.map(({ kind, price, soon }) => (
          <tr key={kind}>
            <th scope="row">
              {KINDS[kind]?.[language] ?? kind}{' '}
              {id === 'overall-usual-start' && <small>{TAKES[kind]?.[language]}</small>}
            </th>
            <td data-at={FIRST[language]}>{cell(price)}</td>
            <td data-at={AGAIN[language]}>{cell(soon)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
