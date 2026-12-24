import { PROGRAM } from '../../../src/data/program.ts'
import { int } from '../../../src/format.ts'
import { Button, ProgramMark, State, Underlined } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Select } from './data.server.ts'
import { Demo } from './demo.tsx'
import { BADGES, CARD, NOT_PUBLIC, partPath, saidOf, STANDINGS, WHAT } from './words.ts'

type HeroProps = Pick<Select, 'counts' | 'examples' | 'pasted'> & { repository: string }

/** What our own program is, for somebody who never heard of it, beside a picture that one can try. */
export function Hero({ counts, repository, ...shown }: HeroProps) {
  const { t, language, path } = useLanguage()
  return (
    <header className="ren-hero">
      <div className="ren-what">
        <h1>
          <ProgramMark />
          <Underlined>{PROGRAM}</Underlined>
        </h1>
        <p>{WHAT[language]}</p>
        <div className="ren-get">
          <Button to={`${path(partPath('install'))}#${CARD}`} primary icon="download-simple">
            {t(`Install ${PROGRAM}`, `Instalar o ${PROGRAM}`)}
          </Button>
          {!repository && <span>{NOT_PUBLIC[language]}</span>}
        </div>
        <ul className="ren-counts" aria-label={t('Today', 'Hoje')}>
          {saidOf(counts).map((standing) => (
            <li key={standing}>
              <State is={counts[standing] === 0 ? 'none' : STANDINGS[standing].tone}>
                {BADGES[standing](int(language, counts[standing]))[language]}
              </State>
            </li>
          ))}
        </ul>
      </div>
      <Demo {...shown} />
    </header>
  )
}
