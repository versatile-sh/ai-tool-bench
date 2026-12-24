import type { Words } from '../../../src/data/status.ts'
import { Button } from '../../kit/index.tsx'
import { SmallGauge } from '../gauge.tsx'
import { useLanguage } from '../use-language.ts'
import { OWN_TEST, OWN_TEST_AT, REPEAT_AT } from './words.ts'

/** The three lines of a test that say the most, as they stand in its file. */
const LINES: { key: string; value: string; says: Words }[] = [
  { key: 'run', value: '"cat {file}"', says: { en: 'without your tool', 'pt-br': 'sem a sua ferramenta' } },
  { key: 'run', value: '"my-tool < {file}"', says: { en: 'with it', 'pt-br': 'com ela' } },
  {
    key: 'facts',
    value: "'error (E\\d+)'",
    says: { en: 'must not get lost', 'pt-br': 'não pode se perder' },
  },
]

/** A test as the text file that it is, with a line that runs into the needle. */
function Sheet() {
  const { language } = useLanguage()
  return (
    <div className="sel-sheet">
      <figure>
        <figcaption>case.toml</figcaption>
        <ul>
          {LINES.map(({ key, value, says }) => (
            <li key={value}>
              <code>
                {key} = <span>{value}</span>
              </code>{' '}
              <small>{says[language]}</small>
            </li>
          ))}
        </ul>
      </figure>
      <i aria-hidden="true" />
      <SmallGauge still />
    </div>
  )
}

/** The bench itself, for who has a tool of their own: what one writes, what comes out, and where it is explained. */
export function Bench() {
  const { t, language } = useLanguage()
  return (
    <section className="sel-plate" aria-labelledby="hf-bench">
      <Sheet />
      <h2 id="hf-bench">{OWN_TEST.name[language]}</h2>
      <p>
        {OWN_TEST.how[language]} {OWN_TEST.same[language]}
      </p>
      <div className="sel-actions">
        <Button href={OWN_TEST_AT}>{t('See how, on GitHub', 'Ver como, no GitHub')}</Button>
        <a href={REPEAT_AT}>{t('Or only repeat ours', 'Ou só repita os nossos')}</a>
      </div>
    </section>
  )
}
