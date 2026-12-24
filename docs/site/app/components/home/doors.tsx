import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import { timesOf } from '../vxc/bars.tsx'
import { OURS, RIVAL } from '../vxc/words.ts'
import type { HomeData } from './data.server.ts'
import { Glyph } from './icons.tsx'

function Door({
  to,
  name,
  says,
  children,
}: {
  to: string
  name: string
  says: string
  children?: ReactNode
}) {
  const { path } = useLanguage()
  return (
    <li>
      <Link to={path(to)}>
        <h3>{name}</h3>
        <p>{says}</p>
        {children}
        <Glyph name="arrow" />
      </Link>
    </li>
  )
}

/** The three parts of the site, each with what is behind it. */
export function Doors({ doors, tools, waiting }: Pick<HomeData, 'doors' | 'waiting'> & { tools: number }) {
  const { t, language } = useLanguage()
  const { people, vxc } = doors
  const skills = people.reduce((sum, person) => sum + person.skills, 0)
  const times = vxc && timesOf(language, vxc)
  const faster = vxc !== undefined && vxc[1] < vxc[0]
  const longest = Math.max(...(vxc ?? [1]))
  return (
    <section className="hf-section" aria-labelledby="hf-doors">
      <header className="hf-head">
        <h2 id="hf-doors">{t('Where to go', 'Para onde ir')}</h2>
      </header>
      <ul className="hf-doors">
        <Door
          to="/ai"
          name={t('AI tools', 'Ferramentas de IA')}
          says={t(
            waiting.length
              ? `${int(language, tools)} with results, ${int(language, waiting.length)} waiting for Claude.`
              : `${int(language, tools)}, each with its result.`,
            waiting.length
              ? `${int(language, tools)} com resultado, ${int(language, waiting.length)} esperando o Claude.`
              : `${int(language, tools)}, cada uma com o seu resultado.`,
          )}
        />
        <Door
          to="/skills"
          name={t('AI skills', 'Skills de IA')}
          says={t(
            `${int(language, skills)} skills by ${people.map(({ name }) => name).join(', ')}.`,
            `${int(language, skills)} skills de ${people.map(({ name }) => name).join(', ')}.`,
          )}
        />
        <Door
          to="/vxc"
          name="vxc"
          says={
            faster
              ? t(
                  `Our own linter: ${times} as fast as ${RIVAL} on a first check.`,
                  `Nosso linter: ${times} mais rápido que o ${RIVAL} na primeira checagem.`,
                )
              : t(`Our own linter, against ${RIVAL}.`, `Nosso linter, comparado ao ${RIVAL}.`)
          }
        >
          {vxc && (
            <span className="hf-race" aria-hidden="true">
              {[RIVAL, OURS].map((name, at) => (
                <span
                  key={name}
                  data-tone={at === 1 && faster ? 'good' : undefined}
                  style={vars({ '--of': vxc[at]! / longest })}
                >
                  <b>{name}</b>
                  <i />
                </span>
              ))}
            </span>
          )}
        </Door>
      </ul>
    </section>
  )
}
