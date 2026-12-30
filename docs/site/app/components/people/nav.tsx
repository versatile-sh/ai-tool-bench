import { Link } from 'react-router'
import { Mark, type Tone } from '../../figures/state.tsx'
import { noResult } from '../results/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Person } from './data.server.ts'
import { NO_FAIR_TEST, NO_FAIR_TEST_KNOWN } from './untested.ts'

/** Every skill on the plan by its author. A test with a result stands out; the others stay quiet. */
export function SkillNav({
  people,
  opened,
  tested,
}: {
  people: Person[]
  opened: string
  tested: Record<string, Tone>
}) {
  const { t, language, path } = useLanguage()
  return (
    <nav className="skill-nav p-card k-card" id="skills" aria-label={t('All skills', 'Todas as skills')}>
      {people.map(({ id: person, short, skills }) => (
        <section key={person}>
          <h2>{short}</h2>
          <ul>
            {skills.map(({ id, name }) => {
              const tone = tested[name]
              return (
                <li key={id}>
                  <Link
                    to={path(`/skills/${person}/${name}`)}
                    aria-current={id === opened ? 'page' : undefined}
                    data-tested={tone ? true : undefined}
                    prefetch="intent"
                    viewTransition
                  >
                    <span>{name}</span>
                    {!tone && NO_FAIR_TEST[id] && (
                      <small>
                        <Mark is="none" />
                        <span className="p-hidden">{NO_FAIR_TEST_KNOWN[language]}</span>
                      </small>
                    )}
                    {tone && (
                      <small>
                        <Mark is={tone} />
                        {t('tested', 'testada')}
                      </small>
                    )}
                  </Link>
                </li>
              )
            })}
          </ul>
        </section>
      ))}
      <p>
        <span>
          <Mark is="none" /> {NO_FAIR_TEST_KNOWN[language].toLowerCase()}
        </span>
        <span>
          {t('The others: ', 'As outras: ')}
          {noResult({ t }).toLowerCase()}
        </span>
      </p>
    </nav>
  )
}
