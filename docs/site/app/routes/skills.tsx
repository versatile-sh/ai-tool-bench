import { data, type MetaDescriptor } from 'react-router'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { fiveOfSkill } from '../components/five/data.server.ts'
import { Five } from '../components/five/five.tsx'
import { people as planned } from '../components/people/data.server.ts'
import { openedIn } from '../components/people/address.ts'
import { SkillNav } from '../components/people/nav.tsx'
import { resultOf, testedSkills } from '../components/people/result.server.ts'
import { TestedSkill } from '../components/people/result.tsx'
import { PlannedSkill } from '../components/people/skill.tsx'
import { openedText } from '../components/people/texts.server.ts'
import { noResult } from '../components/results/words.ts'
import { useLanguage } from '../components/use-language.ts'
import { Marked } from '../kit/marks.tsx'
import { PageHead } from '../figures/page.tsx'
import '../styles/skills.css'
import type { Route } from './+types/skills'

/** The chosen skill, or the first one with a result. A name that is not on the plan is not a page. */
export function loader({ params, request }: Route.LoaderArgs) {
  const people = planned()
  const tested = testedSkills()
  const from = params.person ? people.filter(({ id }) => id === params.person) : people
  const all = from.flatMap((person) => person.skills.map((skill) => ({ person, skill })))
  const chosen = params.skill
    ? all.find(({ skill }) => skill.name === params.skill)
    : (all.find(({ skill }) => tested[skill.name]) ?? all[0])
  if ((params.person || params.skill) && !chosen) throw data(null, { status: 404 })
  const result = chosen && resultOf(chosen.skill.name)
  const { searchParams } = new URL(request.url)
  return {
    people,
    tested,
    opened: chosen && {
      ...chosen,
      result,
      five: result && fiveOfSkill(chosen.skill.name),
      text: result && openedText(chosen.skill.name, openedIn(searchParams, result.example), result.example),
    },
  }
}

/** Title and description in the language of the address. */
export const meta = ({ location, loaderData }: Route.MetaArgs): MetaDescriptor[] => {
  const opened = loaderData?.opened
  const name = opened ? `${opened.skill.name}, ${opened.person.short}` : undefined
  return languageOf(location.pathname).id === 'en'
    ? pageMeta(
        location.pathname,
        name ? `AI skills: ${name}` : 'AI skills',
        'The most installed skills of three authors, and how each one is tested: the same job without and with the skill.',
      )
    : pageMeta(
        location.pathname,
        name ? `Skills de IA: ${name}` : 'Skills de IA',
        'As skills mais instaladas de três autores, e como cada uma é testada: a mesma tarefa sem e com a skill.',
      )
}

/** Every skill at the left, the opened one beside it: its result, or how it will be tested. */
export default function Skills({ loaderData: { people, tested, opened } }: Route.ComponentProps) {
  const { t } = useLanguage()
  const count = people.reduce((sum, { skills }) => sum + skills.length, 0)
  return (
    <div className="k-page p-cards skills">
      <PageHead
        name={
          <>
            {t('AI ', '')}
            <Marked>{t('skills', 'Skills')}</Marked>
            {t('', ' de IA')}
          </>
        }
        say={t(
          'A skill is a text with a way of working, which the agent reads before it starts. Each one gets a job of its own, with and without it.',
          'Uma skill é um texto com um jeito de trabalhar, que o agente lê antes de começar. Cada uma ganha uma tarefa só dela, com e sem a skill.',
        )}
      >
        <a className="skill-jump" href="#skills">
          {t(`All ${count} skills`, `Todas as ${count} skills`)}
        </a>
      </PageHead>
      {opened ? (
        <>
          <SkillNav people={people} opened={opened.skill.id} tested={tested} />
          <div className="skill-pane" key={opened.skill.id}>
            {opened.result ? (
              <TestedSkill
                person={opened.person}
                skill={opened.skill}
                result={opened.result}
                text={opened.text}
              >
                {opened.five && (
                  <Five
                    of={opened.five}
                    name={opened.skill.name}
                    lead={t(
                      'The skill against Claude alone, in a typical job',
                      'A skill contra só o Claude, numa tarefa típica',
                    )}
                    said
                  />
                )}
              </TestedSkill>
            ) : (
              <PlannedSkill skill={opened.skill} />
            )}
          </div>
        </>
      ) : (
        <p className="skill-none">{noResult({ t })}.</p>
      )}
    </div>
  )
}
