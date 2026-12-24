import { int } from '../../../src/format.ts'
import { Mark } from '../../kit/state.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import type { HomeData } from './data.server.ts'
import { TONE_NAMES, TONES } from './words.ts'

/** What the site is, who it is for, and how many tools ended under each verdict. */
export function About({ counts }: Pick<HomeData, 'counts'>) {
  const { t, language } = useLanguage()
  const tiles = TONES.filter((tone) => counts[tone] > 0 || tone === 'good' || tone === 'bad')
  return (
    <section className="hf-section" aria-labelledby="hf-about">
      <header className="hf-head">
        <h2 id="hf-about">{t('What this is', 'O que é isto')}</h2>
        <p>
          {t(
            'AI tools promise that Claude will read less and cost you less. We test each promise on the same work, without and with the tool.',
            'Ferramentas de IA prometem que o Claude vai ler menos e custar menos. Testamos cada promessa no mesmo trabalho, sem e com a ferramenta.',
          )}
        </p>
        <p>
          {t(
            'It is for anyone who pays for an AI and has to decide what to install.',
            'É para quem paga por uma IA e precisa decidir o que instalar.',
          )}
        </p>
      </header>
      <ul className="hf-counts" style={vars({ '--tiles': String(tiles.length) })}>
        {tiles.map((tone) => (
          <li key={tone} data-tone={counts[tone] ? tone : 'none'}>
            <b>{int(language, counts[tone])}</b>
            <span>
              <Mark is={tone} />
              {TONE_NAMES[tone][language]}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}
