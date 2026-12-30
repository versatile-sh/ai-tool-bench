import { PROGRAM } from '../../../src/data/program.ts'
import type { Source } from '../../../src/data/select.ts'
import { Button } from '../../kit/button.tsx'
import { ProgramMark } from '../../figures/program-mark.tsx'
import { Underlined } from '../../kit/marks.tsx'
import { clay } from '../../kit/clay-pieces.ts'
import { Clay } from '../../kit/clay.tsx'
import { useLanguage } from '../use-language.ts'
import { BETWEEN, CARD, CLAIM, CODE, NOT_PUBLIC, partPath } from './words.ts'

/** What our own program is, for somebody who never heard of it. */
export function Hero({ repository }: Pick<Source, 'repository'>) {
  const { t, language, path } = useLanguage()
  return (
    <header className="ren-hero">
      <Clay piece={clay.leaves} size="clamp(7rem, 14vw, 10rem)" first arrives />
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
          <Button href={`${path(partPath('install'))}#${CARD}`} main size="large" icon="download-simple">
            {t(`Install ${PROGRAM}`, `Instalar o ${PROGRAM}`)}
          </Button>
          {repository ? (
            <Button size="large" icon="github-logo" href={repository}>
              {CODE[language]}
            </Button>
          ) : (
            <span>{NOT_PUBLIC[language]}</span>
          )}
        </div>
      </div>
    </header>
  )
}
