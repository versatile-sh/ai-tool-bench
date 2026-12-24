import { useState } from 'react'
import { useLanguage } from '../use-language.ts'

const PIECES = /("(?:[^"\\]|\\.)*"|\s+)/

function kindOf(piece: string, first: boolean): string {
  if (first) return 'program'
  if (piece.startsWith('"')) return 'string'
  if (piece.startsWith('-')) return 'flag'
  return /[./]/.test(piece) ? 'path' : 'word'
}

/** A command in its colours: the program, its flags, its strings and its files. */
export function Command({ children }: { children: string }) {
  const pieces = children.split(PIECES).filter(Boolean)
  const program = pieces.findIndex((piece) => !/^\s+$/.test(piece))
  return (
    <code className="hf-command">
      {pieces.map((piece, index) =>
        /^\s+$/.test(piece) ? (
          ' '
        ) : (
          <span key={index} data-code={kindOf(piece, index === program)}>
            {piece}
          </span>
        ),
      )}
    </code>
  )
}

/** Copies a command. Without script there is no button and the command is still there to select. */
export function Copy({ text }: { text: string }) {
  const { t } = useLanguage()
  const [done, setDone] = useState(false)
  const copy = () => {
    void navigator.clipboard?.writeText(text).then(() => {
      setDone(true)
      setTimeout(() => setDone(false), 1600)
    })
  }
  return (
    <button type="button" className="hf-copy" onClick={copy}>
      <span aria-live="polite">{done ? t('Copied', 'Copiado') : t('Copy', 'Copiar')}</span>
    </button>
  )
}
