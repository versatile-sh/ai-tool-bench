import type { ReactNode } from 'react'
import { Facts } from '../../kit/page.tsx'
import { Fold } from '../../figures/fold.tsx'
import { Panel } from '../../figures/panel.tsx'
import { State } from '../../figures/state.tsx'
import { noResult } from '../results/words.ts'
import { useLanguage } from '../use-language.ts'
import { CHECKS } from './checks.ts'
import type { Skill } from './data.server.ts'
import { Picture } from './picture.tsx'
import { planPt } from './plan.pt.ts'
import { NO_FAIR_TEST, NO_FAIR_TEST_KNOWN } from './untested.ts'
import { told } from './words.ts'

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** What the plan says about a test, with the facts of its run when there was one. */
export function TestFacts({ skill, more }: { skill: Skill; more?: [ReactNode, ReactNode][] }) {
  const { t, language } = useLanguage()
  const inOurs = (text: string) => capital((language === 'en' ? undefined : planPt[text]) ?? text)
  const rows: [ReactNode, ReactNode][] = [
    [
      t('The author says', 'O autor diz'),
      <q key="promise" lang="en">
        {skill.promise}
      </q>,
    ],
    [t('The job', 'A tarefa'), inOurs(skill.job)],
    [t('Right or wrong', 'Certo ou errado'), inOurs(skill.judge)],
    [t('Also counted', 'Também contamos'), inOurs(skill.second)],
  ]
  if (skill.unjudged) rows.push([t('Not judged', 'Fica de fora'), inOurs(skill.unjudged)])
  return <Facts items={more ? rows.concat(more) : rows} />
}

/** A skill that we cannot test fairly: what its author says it does, and why there is no test. */
function UntestedSkill({ skill, why }: { skill: Skill; why: string }) {
  const { t, language } = useLanguage()
  return (
    <Panel as="h2" title={skill.name} actions={<State is="none">{NO_FAIR_TEST_KNOWN[language]}</State>}>
      <div className="skill-opened">
        <p className="skill-does">{told(language, skill.id, skill.promise, skill.counts).does}</p>
        <p className="skill-why">{why}</p>
        <p className="skill-says">
          {t('The author says: ', 'O autor diz: ')}
          <q lang="en">{skill.promise}</q>
        </p>
      </div>
    </Panel>
  )
}

/** A skill without a result: what it is for, how its promise is checked, and the number that will decide. */
export function PlannedSkill({ skill }: { skill: Skill }) {
  const { t, language } = useLanguage()
  const { does, counts } = told(language, skill.id, skill.promise, skill.counts)
  const check = CHECKS[skill.id]
  const why = NO_FAIR_TEST[skill.id]
  if (why) return <UntestedSkill skill={skill} why={why[language]} />
  return (
    <Panel as="h2" title={skill.name} actions={<State is="none">{noResult({ t })}</State>}>
      <div className="skill-opened">
        <p className="skill-does">{does}</p>
        {check && (
          <figure>
            <Picture steps={check.steps} />
            <figcaption>{check.how[language]}</figcaption>
          </figure>
        )}
        <p className="skill-number">
          <span>{t('The number that decides', 'O número que decide')}</span>
          <b>{capital(counts)}</b>
        </p>
      </div>
      <Fold title={t('The whole test', 'O teste inteiro')}>
        <TestFacts skill={skill} />
      </Fold>
    </Panel>
  )
}
