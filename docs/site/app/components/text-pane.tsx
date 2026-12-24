import { useState, type UIEvent } from 'react'
import type { Segment } from '../../src/data/facts.ts'
import type { Withheld } from '../../src/data/item.server.ts'
import { int } from '../../src/format.ts'
import { useLanguage } from './use-language.ts'

const ROW = 20

const isLines = (value: unknown): value is Segment[][] =>
  Array.isArray(value) && value.every((line) => Array.isArray(line))
const OVERSCAN = 20
const VIEW = 560

export function Pieces({ pieces, arm }: { pieces: Segment[]; arm: string }) {
  return (
    <>
      {pieces.map((piece, index) =>
        piece.lost?.includes(arm) ? (
          <mark key={index} className="lost">
            {piece.text}
          </mark>
        ) : (
          piece.text
        ),
      )}
    </>
  )
}

/** Only the lines on screen are drawn, so a text of any length scrolls at the same speed. */
function Windowed({ lines, arm }: { lines: Segment[][]; arm: string }) {
  const [top, setTop] = useState(0)
  const first = Math.max(0, Math.floor(top / ROW) - OVERSCAN)
  const last = Math.min(lines.length, Math.ceil((top + VIEW) / ROW) + OVERSCAN)
  return (
    <div
      className="windowed"
      style={{ height: VIEW }}
      onScroll={(event: UIEvent<HTMLDivElement>) => setTop(event.currentTarget.scrollTop)}
      tabIndex={0}
    >
      <pre style={{ height: lines.length * ROW }}>
        <span style={{ display: 'block', transform: `translateY(${first * ROW}px)` }}>
          {lines.slice(first, last).map((line, index) => (
            <span key={first + index} className="row">
              <Pieces pieces={line} arm={arm} />
              {'\n'}
            </span>
          ))}
        </span>
      </pre>
    </div>
  )
}

/** A published text: whole when it is short; its first lines, and the rest on demand, when it is long. */
export function TextPane({
  text,
  preview,
  arm,
  side,
  base,
  characters,
  withheld,
}: {
  withheld?: Withheld | undefined
  text?: Segment[]
  preview?: Segment[]
  /** The side whose lost facts are marked. */
  arm: string
  /** The side whose text this is. */
  side: string
  base: string
  characters?: number
}) {
  const { copy, language, t } = useLanguage()
  const [lines, setLines] = useState<Segment[][] | null>(null)
  const [state, setState] = useState<'idle' | 'loading' | 'failed'>('idle')
  if (text) {
    return (
      <pre className="text">
        <code>
          <Pieces pieces={text} arm={arm} />
        </code>
      </pre>
    )
  }
  if (withheld)
    return (
      <p className="no-text">
        {withheld.why[language]} <code>{withheld.command}</code> {t('writes it to', 'grava o texto em')}{' '}
        <code>{withheld.folder}</code> {t('on your computer.', 'no seu computador.')}
      </p>
    )
  if (!preview) return <p className="no-text">{copy.itemView.noText}</p>
  const load = async () => {
    setState('loading')
    try {
      const response = await fetch(`${base}/lines/${encodeURIComponent(side)}`)
      if (!response.ok) throw new Error(response.statusText)
      const body: unknown = await response.json()
      if (!isLines(body)) throw new Error('not a text')
      setLines(body)
      setState('idle')
    } catch {
      setState('failed')
    }
  }
  return (
    <div className="large">
      {lines ? (
        <Windowed lines={lines} arm={arm} />
      ) : (
        <pre className="text">
          <code>
            <Pieces pieces={preview} arm={arm} />
          </code>
        </pre>
      )}
      <div className="large-actions">
        {!lines && (
          <button
            type="button"
            className="k-button"
            onClick={() => void load()}
            disabled={state === 'loading'}
          >
            {state === 'loading'
              ? copy.itemView.loading
              : copy.itemView.showAll(int(language, characters ?? 0))}
          </button>
        )}
        {state === 'failed' && <p role="alert">{copy.itemView.failed}</p>}
      </div>
    </div>
  )
}
