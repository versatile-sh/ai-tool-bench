import { useState } from 'react'
import { Link } from 'react-router'
import { isSlight } from '../../../src/data/duel.ts'
import { int } from '../../../src/format.ts'
import { Segmented } from '../../figures/segmented.tsx'
import { State } from '../../figures/state.tsx'
import { BeforeAfter } from '../before-after.tsx'
import { useLanguage } from '../use-language.ts'
import type { Recorded } from './example.ts'
import { Turns } from './turns.tsx'

/** How much shorter or longer the text got, and what of it is still there. */
function Badges({ of }: { of: Recorded }) {
  const { t, language } = useLanguage()
  const size = `${int(language, Math.abs(of.change))}%`
  const length = () => {
    if (isSlight(of.change)) return t('same length', 'mesmo tamanho')
    return of.change < 0
      ? t(`${size} shorter`, `${size} mais curto`)
      : t(`${size} longer`, `${size} mais longo`)
  }
  const facts = of.facts
  const kept = () => {
    if (!facts) return null
    const [count, all] = [int(language, facts.count), int(language, facts.of)]
    const noun = facts.noun[language]
    return facts.lost
      ? t(`${count} of ${all} ${noun} lost`, `perdeu ${count} de ${all} ${noun}`)
      : t(`${count} of ${all} ${noun} kept`, `manteve ${count} de ${all} ${noun}`)
  }
  return (
    <p className="y-badges">
      <State is={of.tone}>{length()}</State>
      {facts && <State is={facts.lost ? 'bad' : 'good'}>{kept()}</State>}
    </p>
  )
}

/** The command of one recorded text, both sides of it and the way to the whole outputs. */
function Shown({ of, name }: { of: Recorded; name: string }) {
  const { t, path } = useLanguage()
  return (
    <>
      {of.command && of.command !== of.label && (
        <p className="y-asked" lang="en">
          <code>{of.command}</code>
        </p>
      )}
      <BeforeAfter pages={[of.page]} before={t('Without', 'Sem')} after={t(`With ${name}`, `Com ${name}`)} />
      {of.href && (
        <Link className="y-whole" to={path(of.href)}>
          {t('Both whole outputs', 'As duas saídas inteiras')}
        </Link>
      )}
    </>
  )
}

const keyOf = ({ key }: Recorded): string => key

/** One recorded text without and with the tool, side by side, and the choice of another one. */
export function Example({ examples, name }: { examples: Recorded[]; name: string }) {
  const { t } = useLanguage()
  const [chosen, setChosen] = useState<string>()
  const one = examples.find(({ key }) => key === chosen) ?? examples[0]
  if (!one) return null
  return (
    <section className="y-block y-example k-card" aria-labelledby="y-example">
      <h2 id="y-example">{t('One real example', 'Um exemplo real')}</h2>
      <Turns of={examples} keyOf={keyOf} chosen={one.key}>
        {(of) => <Badges of={of} />}
      </Turns>
      {examples.length > 1 && (
        <Segmented
          name="example"
          legend={t('Example', 'Exemplo')}
          options={examples.map(({ key, label }) => ({ value: key, label }))}
          value={one.key}
          onChange={setChosen}
        />
      )}
      <Turns of={examples} keyOf={keyOf} chosen={one.key}>
        {(of) => <Shown of={of} name={name} />}
      </Turns>
    </section>
  )
}
