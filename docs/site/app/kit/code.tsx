import { LOST, piecesOf, type Painted } from './painted.ts'
import './code.css'

/** The runs of a coloured text, for use inside a `<pre>` or a `<code>`. Lost parts are marked. */
export function Ink({ of }: { of: Painted }) {
  return piecesOf(of).map(({ text, kind }, index) => {
    if (!kind) return text
    return kind === LOST ? (
      <mark key={index} className="lost">
        {text}
      </mark>
    ) : (
      <span key={index} className={`c-${kind}`}>
        {text}
      </span>
    )
  })
}

/** A coloured output in its own well. It can be reached with the keyboard when it scrolls. */
export function Code({ of, label, tall }: { of: Painted; label?: string; tall?: boolean }) {
  return (
    <pre className="k-code" data-tall={tall || undefined} aria-label={label} tabIndex={tall ? 0 : undefined}>
      <code>
        <Ink of={of} />
      </code>
    </pre>
  )
}

/** A coloured command or file name on one line, with a prompt that is not part of its text. */
export function CommandLine({ of, prompt = true }: { of: Painted; prompt?: boolean }) {
  return (
    <code className="k-command" data-prompt={prompt || undefined}>
      <Ink of={of} />
    </code>
  )
}
