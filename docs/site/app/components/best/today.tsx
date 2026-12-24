import { Fragment, type ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { Words, type Tone } from '../../kit/index.tsx'
import { Badges } from '../badges.tsx'
import { capital, share } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Offer, Today as Said } from './data.server.ts'
import { lossBadge, savedWords, spokenWay } from './words.ts'

const NAMED = 3

/** A label and what is said about it, the louder the surer: `proven` before what `helps` before the rest. */
const Line = ({
  is,
  label,
  as,
  children,
}: {
  is: Tone
  label: string
  as?: 'proven' | 'helps'
  children: ReactNode
}) => (
  <div data-as={as}>
    <dt>
      <Badges of={[{ tone: is, text: label }]} />
    </dt>
    {children}
  </div>
)

/** A gain, and behind it in a badge what speaks against it. */
const Caught = ({ by, children }: { by?: string; children: ReactNode }) => (
  <dd className="best-caught">
    <span>{children}</span>
    {by && (
      <>
        <span className="p-hidden">, </span>
        <Badges of={[{ tone: 'even', text: by }]} />
      </>
    )}
  </dd>
)

function Name({ text, href }: { text: string; href?: string }) {
  const { path } = useLanguage()
  return href ? <Link to={path(href)}>{text}</Link> : <b>{text}</b>
}

/** One way that won in whole jobs: what it saves there, and in a badge what its text loses. */
function Way({ way }: { way: Offer }) {
  const { t, language } = useLanguage()
  const saved = share(language, way.change)
  const name = (spokenWay(way.name) ?? way.name)[language]
  return (
    <Caught by={lossBadge(language, way.parts)}>
      <Name text={way.plain ? capital(name) : name} href={way.href} />
      {t(' makes a job ', ' deixa a tarefa ')}
      <Words is="good">{t(`${saved} cheaper`, `${saved} mais barata`)}</Words>
    </Caught>
  )
}

/** What helps a person today, before what is not proven: each line stands only while the data says it. */
export function Today({ proven, offers, free, dearer }: Said) {
  const { t, language } = useLanguage()
  const [shorter, rest] = [free.typed.length, free.typed.length - NAMED]
  return (
    <dl className="best-today p-card k-card">
      {proven.map(({ name, job, change, metric, href }) => (
        <Line key={`${name} ${job.en}`} is="good" label={job[language]} as="proven">
          <dd>
            <Name text={name} href={href} />
            {t(' is proven: ', ' está comprovada: ')}
            <Words is="good">{savedWords(language, metric, change)}</Words>
          </dd>
        </Line>
      ))}
      {offers.map(({ id, kind, ways }) => (
        <Line key={id} is="good" label={kind[language]} as="helps">
          {ways.map((way) => (
            <Way key={way.name.en} way={way} />
          ))}
        </Line>
      ))}
      {shorter > 0 && (
        <Line is="good" label={t('Without installing', 'Sem instalar nada')}>
          <Caught
            by={free.untried ? t('not tried in whole jobs yet', 'ainda sem tarefas inteiras') : undefined}
          >
            {int(language, shorter)}{' '}
            {shorter === 1
              ? t('shorter way loses nothing: ', 'jeito mais curto não perde nada: ')
              : t('shorter ways lose nothing: ', 'jeitos mais curtos não perdem nada: ')}
            {free.typed.slice(0, NAMED).map((typed, index) => (
              <Fragment key={typed}>
                {index > 0 && ', '}
                <code>{typed}</code>
              </Fragment>
            ))}
            {rest > 0 && t(` and ${int(language, rest)} more`, ` e mais ${int(language, rest)}`)}
          </Caught>
        </Line>
      )}
      {proven.length === 0 && (
        <Line is="even" label={t('Not proven yet', 'Ainda sem prova')}>
          <dd>{t('No tool is proven for a job.', 'Nenhuma ferramenta está comprovada para uma tarefa.')}</dd>
        </Line>
      )}
      {dearer.length > 0 && (
        <Line is="bad" label={t('Costs more', 'Encarece')}>
          {dearer.map(({ name, change, href }) => (
            <dd key={name}>
              <Name text={name} href={href} />
              {t(' makes a whole job ', ' deixa a tarefa ')}
              <Words is="bad">
                {t(`${share(language, change)} more expensive`, `${share(language, change)} mais cara`)}
              </Words>
            </dd>
          ))}
        </Line>
      )}
    </dl>
  )
}
