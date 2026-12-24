import type { ReactNode } from 'react'
import { PROGRAM } from '../../../src/data/program.ts'
import { Bold, Part, State, type Tone } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import type { Select } from './data.server.ts'
import { pairOf, type Shown } from './pair.ts'

const WHOLE = 100

/** One command without and with our program, as two bars on one scale. */
function Lane({
  row,
  left,
  tone,
  badge,
  children,
}: {
  row: Shown
  left: number
  tone: Tone
  badge: string
  children: ReactNode
}) {
  const { t, language } = useLanguage()
  const bars = [
    { name: t(`Without ${PROGRAM}`, `Sem o ${PROGRAM}`), value: WHOLE },
    { name: t(`With ${PROGRAM}`, `Com o ${PROGRAM}`), value: left },
  ]
  return (
    <li data-tone={tone}>
      <header>
        <h3>
          <code>{row.typed[language]}</code>
        </h3>
        <State is={tone}>{badge}</State>
      </header>
      <dl>
        {bars.map(({ name, value }) => (
          <div key={name}>
            <dt>{name}</dt>
            <dd>
              <i aria-hidden="true" style={vars({ '--share': value / WHOLE })} />
              <b>{Math.round(value)}%</b>
            </dd>
          </div>
        ))}
      </dl>
      <p>{children}</p>
    </li>
  )
}

/** Before and after for two commands: one that a tool gets, and one that nobody touches. */
export function Example({ on, off }: Pick<Select, 'on' | 'off'>) {
  const { t, language } = useLanguage()
  const { handed, alone } = pairOf({ on, off })
  if (!handed && !alone) return null
  return (
    <Part
      id="sel-example"
      title={t('Two commands, before and after', 'Dois comandos, antes e depois')}
      say={t('How much text Claude reads.', 'Quanto texto o Claude lê.')}
    >
      <ul className="sel-lanes">
        {handed && (
          <Lane
            row={handed}
            left={WHOLE + handed.change}
            tone="good"
            badge={`${handed.brief.number[language]} ${handed.brief.of[language]}`}
          >
            <b>{t(`${handed.to.en} does it. `, `${handed.to['pt-br']} faz. `)}</b>
            <Bold>{handed.why[language]}</Bold>
          </Lane>
        )}
        {alone && (
          <Lane row={alone} left={WHOLE} tone="same" badge={t('stays as it is', 'fica como está')}>
            <b>{t(`${alone.to.en} stays out. `, `${alone.to['pt-br']} fica de fora. `)}</b>
            <Bold>{alone.why[language]}</Bold>
          </Lane>
        )}
      </ul>
    </Part>
  )
}
