import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { State, Words, type Tone } from '../../kit/index.tsx'
import { share } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Offer, Today as Said } from './data.server.ts'
import { lostParts, ofPrice, savedWords } from './words.ts'

const NAMED = 3

function Line({ is, label, lead, children }: { is: Tone; label: string; lead?: true; children: ReactNode }) {
  return (
    <li data-lead={lead}>
      <State is={is}>{label}</State>
      <div>{children}</div>
    </li>
  )
}

function Name({ text, href }: { text: string; href?: string }) {
  const { path } = useLanguage()
  return href ? <Link to={path(href)}>{text}</Link> : <b>{text}</b>
}

/** One way that won in whole jobs: what it saves there and what its text loses. */
function Way({ way }: { way: Offer }) {
  const { t, language } = useLanguage()
  const saved = share(language, way.change)
  const [first, ...more] = way.parts
  const lost = lostParts(language, way.plain && first ? [first] : way.parts)
  const name = <Name text={way.name[language]} href={way.href} />
  if (way.plain)
    return (
      <>
        {name}
        {t(', makes it ', ', deixa a tarefa ')}
        <Words is="good">{t(`${saved} cheaper`, `${saved} mais barata`)}</Words>
        {t(' and loses ', ' e perde ')}
        <Words is="mid">{lost}</Words>
        {more.length > 0 && t(', among other things', ', entre outras coisas')}.
      </>
    )
  return (
    <>
      {name}
      {t(' makes a typical job ', ' deixa a tarefa típica ')}
      <Words is="good">{t(`${saved} cheaper`, `${saved} mais barata`)}</Words>
      {t(', and ', ', e se perdem ')}
      <Words is="mid">{lost}</Words>
      {t(' are lost.', '.')}
    </>
  )
}

/** What helps a person today, before what is not proven: each line stands only while the data says it. */
export function Today({ proven, offers, free, dearer }: Said) {
  const { t, language } = useLanguage()
  const [named, rest] = [free.typed.slice(0, NAMED).join(', '), free.typed.length - NAMED]
  return (
    <ul className="best-today p-card k-card">
      {proven.map(({ name, job, change, metric, href }) => (
        <Line key={`${name} ${job.en}`} is="good" label={job[language]} lead>
          <p>
            <Name text={name} href={href} />
            {t(' is proven: ', ' está comprovada: ')}
            <Words is="good">{savedWords(language, metric, change)}</Words>.
          </p>
        </Line>
      ))}
      {offers.map(({ id, kind, ways }) => (
        <Line key={id} is="mid" label={kind[language]} lead>
          {ways.map((way) => (
            <p key={way.name.en}>
              <Way way={way} />
            </p>
          ))}
          <small>
            {t(
              'Nothing turns these on by itself: you accept the loss once.',
              'Nada liga sozinho: você aceita a perda uma vez.',
            )}
          </small>
        </Line>
      ))}
      {free.typed.length > 0 && (
        <Line is="same" label={t('Without installing', 'Sem instalar nada')}>
          <p>
            {t(
              `${int(language, free.typed.length)} shorter ways lose nothing: ${named}`,
              `${int(language, free.typed.length)} jeitos mais curtos não perdem nada: ${named}`,
            )}
            {rest > 0 && t(` and ${int(language, rest)} more`, ` e mais ${int(language, rest)}`)}.
            {free.most !== undefined && (
              <>
                {t(' All together they take at most ', ' Juntos, tiram no máximo ')}
                <b>{ofPrice(language, free.most)}</b>
                {t(' off the price of a usual job.', ' do preço de uma tarefa comum.')}
              </>
            )}
          </p>
        </Line>
      )}
      {proven.length === 0 && (
        <Line is="unknown" label={t('Not proven yet', 'Ainda sem prova')}>
          <p>{t('No tool is proven for a job.', 'Nenhuma ferramenta está comprovada para uma tarefa.')}</p>
        </Line>
      )}
      {dearer.length > 0 && (
        <Line is="bad" label={t('Costs more', 'Encarece')}>
          <p>
            {dearer.map(({ name, change, href }, index) => (
              <span key={name}>
                {index > 0 && ' '}
                <Name text={name} href={href} />
                {t(' makes a whole job ', ' deixa a tarefa ')}
                <Words is="bad">
                  {t(`${share(language, change)} more expensive`, `${share(language, change)} mais cara`)}
                </Words>
                .
              </span>
            ))}
          </p>
        </Line>
      )}
    </ul>
  )
}
