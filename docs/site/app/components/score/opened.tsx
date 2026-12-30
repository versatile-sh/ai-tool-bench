import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { untimedWords } from '../../../src/data/counted.ts'
import type { Proof } from '../../../src/data/proofs.ts'
import type { MeasureId } from '../../../src/data/scorecard.ts'
import { int, percent } from '../../../src/format.ts'
import { CommandLine } from '../../figures/code.tsx'
import { easeHeight } from '../../figures/motion.tsx'
import type { Tone } from '../../figures/state.tsx'
import { Facts } from '../../kit/page.tsx'
import type { LensExample } from '../lens/data.server.ts'
import { Lens } from '../lens/lens.tsx'
import { useLanguage } from '../use-language.ts'
import type { Example, Sample } from './data.server.ts'
import { SamplePair } from './sample.tsx'
import { NAMES, valueOf } from './words.ts'

type Both = Sample & { lens?: LensExample }

type Opened = Both | 'loading' | 'failed'

const isSample = (value: unknown): value is Both =>
  typeof value === 'object' && value !== null && 'without' in value && 'with' in value

/** Both outputs of a row, read when the row is first pointed at or opened; `listen` is the ref of the row. */
export function usePair(proof: Example) {
  const [pair, setPair] = useState<Opened>()
  const load = (): void => {
    if (!proof.pair || (pair && pair !== 'failed')) return
    setPair('loading')
    void fetch(proof.pair)
      .then((response) => response.json())
      .then((body: unknown) => setPair(isSample(body) ? body : 'failed'))
      .catch(() => setPair('failed'))
  }
  const opened = ({ target }: Event): void => {
    if (target instanceof HTMLDetailsElement && target.open) load()
  }
  const listen = (node: HTMLLIElement | null): (() => void) | undefined => {
    node?.addEventListener('toggle', opened, true)
    return node ? () => node.removeEventListener('toggle', opened, true) : undefined
  }
  return { pair, load, listen }
}

const IN_ROW = new Set<MeasureId>(['reasoned', 'requests'])

/** How the job was asked, in the words of a person, and the measures that its row has no column for. */
function Job({ proof, name, measured }: { proof: Proof; name: string; measured?: ReactNode }) {
  const { t, language } = useLanguage()
  const more = proof.measures?.filter(({ id }) => !IN_ROW.has(id)) ?? []
  return (
    <>
      {proof.untimed && <p className="s-untimed">{untimedWords(language, proof.untimed)}</p>}
      {proof.asked && (
        <figure className="s-chat">
          <figcaption>
            {proof.asked.all.length > 1
              ? t(
                  `As a person asked it, in ${int(language, proof.asked.all.length)} ways`,
                  `Como uma pessoa pediu, de ${int(language, proof.asked.all.length)} jeitos`,
                )
              : t('As a person asked it', 'Como uma pessoa pediu')}
          </figcaption>
          {proof.asked.all.map((text) => (
            <blockquote key={text} className="k-slab" lang="en">
              {text}
            </blockquote>
          ))}
        </figure>
      )}
      {measured}
      {!measured && more.length > 0 && (
        <table className="s-job">
          <thead>
            <tr>
              <td />
              <th scope="col">{t('Without', 'Sem')}</th>
              <th scope="col">{name}</th>
            </tr>
          </thead>
          <tbody>
            {more.map(({ id, value: [without, own] }) => (
              <tr key={id}>
                <th scope="row">{NAMES[id][language]}</th>
                <td>{valueOf(language, id, { value: without })}</td>
                <td>{valueOf(language, id, { value: own })}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}

/** What a row opens: how it was asked, its measures, and both outputs. `measured` stands for the table of its measures. */
export function Outputs({
  proof,
  pair,
  name,
  kept,
  tone,
  measured,
}: {
  proof: Proof
  pair?: Opened
  name: string
  kept: string
  tone?: Tone
  measured?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const hidden = typeof pair === 'object' && Boolean(pair.without.withheld ?? pair.with.withheld)
  return (
    <div className="s-opened" ref={easeHeight}>
      <Job proof={proof} name={name} measured={measured} />
      {pair === 'loading' && <p className="s-wait">{t('Reading both outputs…', 'Lendo as duas saídas…')}</p>}
      {pair === 'failed' && (
        <p className="s-wait">{t('They could not be read here.', 'Não deu para ler aqui.')}</p>
      )}
      {typeof pair === 'object' && pair.lens && <Lens example={pair.lens} />}
      {typeof pair === 'object' && !pair.lens && (
        <>
          {pair.without.command && (
            <Facts
              items={[
                [t('Without', 'Sem'), <CommandLine key="without" of={pair.without.command} />],
                [name, pair.with.command && <CommandLine key="with" of={pair.with.command} />],
              ]}
            />
          )}
          <SamplePair
            sample={pair}
            name={name}
            kept={kept}
            delta={{ said: percent(language, proof.change), tone }}
          />
        </>
      )}
      {proof.href && !(typeof pair === 'object' && pair.lens) && (
        <Link className="s-whole k-link" to={path(proof.href)}>
          {hidden
            ? t('The exact record', 'O registro exato')
            : t('Both whole outputs', 'As duas saídas inteiras')}
        </Link>
      )}
    </div>
  )
}
