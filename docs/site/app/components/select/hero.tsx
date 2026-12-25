import { PROGRAM } from '../../../src/data/program.ts'
import type { Source } from '../../../src/data/select.ts'
import { Button, ProgramMark, Underlined } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Select } from './data.server.ts'
import { Demo } from './demo.tsx'
import { BETWEEN, CARD, CLAIM, CODE, NOT_PUBLIC, partPath } from './words.ts'

type HeroProps = Pick<Select, 'examples' | 'pasted'> & Pick<Source, 'repository'>

/** What our own program is, for somebody who never heard of it, beside a picture that one can try. */
export function Hero({ repository, ...shown }: HeroProps) {
  const { t, language, path } = useLanguage()
  return (
    <header className="ren-hero">
      <div className="ren-what">
        <h1>
          <ProgramMark />
          <Underlined>{PROGRAM}</Underlined>
        </h1>
        <div>
          <p className="ren-claim">{CLAIM[language]}</p>
          <p>{BETWEEN[language]}</p>
        </div>
        <div className="ren-get">
          <Button to={`${path(partPath('install'))}#${CARD}`} primary icon="download-simple">
            {t(`Install ${PROGRAM}`, `Instalar o ${PROGRAM}`)}
          </Button>
          {repository ? (
            <Button icon="github-logo" href={repository}>
              {CODE[language]}
            </Button>
          ) : (
            <span>{NOT_PUBLIC[language]}</span>
          )}
        </div>
      </div>
      <Demo {...shown} />
    </header>
  )
}
