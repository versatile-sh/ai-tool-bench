import { Segmented, State, Words, type Tone } from '../../kit/index.tsx'
import { capital } from '../score/words.ts'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { casesOf, type Case } from './cases.ts'
import type { CallRow, Select } from './data.server.ts'
import { Leaves } from './leaves.tsx'
import { Goes } from './parts.tsx'
import { DECISIONS, NEXT, toneFor } from './words.ts'

const WHOLE = 100

/** What the tool does with the text, under its name. */
function Does({ standing }: Pick<CallRow, 'standing'>) {
  const { t } = useLanguage()
  if (standing === 'on') return t('shortens the text', 'encurta o texto')
  if (standing === 'asks') return t('only with your yes', 'só com o seu sim')
  return t('stays out', 'fica de fora')
}

/** The decision, and why the tool stays out where the loss below does not say it already. */
function Decided({ row: { standing, reason, no, next }, tone }: { row: CallRow; tone: Tone }) {
  const { language } = useLanguage()
  const open = standing === 'waits' || (standing === 'off' && reason !== 'no-quality')
  return (
    <>
      <State is={tone}>{DECISIONS[standing][language]}</State> {open && <small>{no[language]}</small>}
      {next && <small> {NEXT[language]}</small>}
    </>
  )
}

/** What it saves in large letters, and right under it what its text loses. */
function Saves({ row: { brief, loses, no }, tone }: { row: CallRow; tone: Tone }) {
  const { t, language } = useLanguage()
  return (
    <>
      <p className="ren-saves">
        {brief && <Words is={tone}>{brief.number[language]}</Words>}{' '}
        <span>{(brief?.of ?? no)[language]}</span>
      </p>
      <small>
        {loses ? capital(loses[language]) : t('Nobody counted the loss', 'Ninguém contou a perda')}
      </small>
    </>
  )
}

/** What comes in, the way that it takes, and what that saves and loses. */
function Shown({ of: { what, pasted, row } }: { of: Case }) {
  const { t, language } = useLanguage()
  const { standing, toned, change, priced, to } = row
  const tone = toneFor(standing, toned.tone)
  return (
    <div className="ren-case">
      <Leaves
        joined={standing === 'on'}
        black={
          <>
            <small>{pasted ? t('You paste', 'Você cola') : t('Claude runs', 'O Claude roda')}</small>{' '}
            {pasted ? <b>{what[language]}</b> : <code>{what[language]}</code>}
          </>
        }
        pink={
          <>
            <Goes to={to} tool={row.tool} />{' '}
            <small>
              <Does standing={standing} />
            </small>
          </>
        }
        beside={<Decided row={row} tone={tone} />}
        below={<Saves row={row} tone={tone} />}
      />
      <p className="p-hidden">
        {priced
          ? t('What the whole job costs', 'Quanto custa a tarefa inteira')
          : t('How much text Claude reads', 'Quanto texto o Claude lê')}
      </p>
      <TwoBars before={t('Without it', 'Sem ela')} after={to[language]} left={WHOLE + change} tone={tone} />
    </div>
  )
}

/** The explanation as a picture: somebody picks what comes in and sees who gets it, what it saves and what is lost. The choice alone shows its case, so it works without a script. */
export function Demo(props: Pick<Select, 'examples' | 'pasted'>) {
  const { t, language } = useLanguage()
  const cases = casesOf(props)
  if (cases.length === 0) return null
  return (
    <div className="ren-demo k-card">
      <Segmented
        name="ren-case"
        legend={t('What comes in', 'O que chega')}
        options={cases.map(({ id, name, pasted }) => ({
          value: id,
          label: pasted ? name[language] : <code>{name[language]}</code>,
        }))}
      />
      <div className="ren-cases">
        {cases.map((one) => (
          <Shown key={one.id} of={one} />
        ))}
      </div>
    </div>
  )
}
