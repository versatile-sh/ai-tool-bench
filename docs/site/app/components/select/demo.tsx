import { State, Segmented } from '../../kit/index.tsx'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { casesOf, type Case } from './cases.ts'
import type { CallRow, Select } from './data.server.ts'
import { Leaves } from './leaves.tsx'
import { Goes } from './parts.tsx'
import { DECISIONS, toneFor } from './words.ts'

const WHOLE = 100

/** Why it decides like this, in one short line. */
function Reason({ row: { standing, priced, no } }: { row: CallRow }) {
  const { t, language } = useLanguage()
  if (standing === 'on')
    return priced
      ? t('Whole jobs cost less, and the work stays right.', 'A tarefa inteira custa menos e sai certa.')
      : t('Shorter, and the work stays right.', 'Mais curto, e o trabalho sai certo.')
  if (standing === 'asks')
    return t('It saves, but something gets lost. You decide.', 'Economiza, mas algo se perde. Você decide.')
  if (standing === 'waits')
    return t('A test with whole jobs is still missing.', 'Falta um teste com tarefas inteiras.')
  return `${no[language]}.`
}

/** What stands under the name of the tool: whether it gets the text. */
function Gets({ standing }: Pick<CallRow, 'standing'>) {
  const { t } = useLanguage()
  if (standing === 'on') return t('Claude reads its short text', 'o Claude lê o texto curto dela')
  if (standing === 'asks') return t('only after your yes', 'só depois do seu sim')
  return t('stays out, Claude reads the original', 'fica de fora, o Claude lê o original')
}

/** What comes in, the way that it takes, and what that saves and loses. */
function Shown({ of: { what, pasted, row } }: { of: Case }) {
  const { t, language } = useLanguage()
  const { standing, toned, change, lost, priced, to } = row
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
              <Gets standing={standing} />
            </small>
          </>
        }
        beside={
          <>
            <State is={tone}>{DECISIONS[standing][language]}</State>{' '}
            <small>
              <Reason row={row} />
            </small>
          </>
        }
        below={
          <>
            <small>{t('Lost', 'Se perde')}</small>{' '}
            <span>{lost?.[language] ?? t('not counted', 'não contado')}</span>
          </>
        }
      />
      <div className="ren-bars">
        <p>
          {priced
            ? t('What the whole job costs', 'Quanto custa a tarefa inteira')
            : t('How much text Claude reads', 'Quanto texto o Claude lê')}
        </p>
        <TwoBars
          before={t('Without it', 'Sem ela')}
          after={to[language]}
          left={WHOLE + change}
          tone={toned.tone}
        />
      </div>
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
      <p>{t('Pick one and see what happens.', 'Escolha um e veja o que acontece.')}</p>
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
