import { useState } from 'react'
import { useLanguage } from './use-language.ts'
import './copy.css'

/** Copies a text. Without script there is no button and the text is still there to select. */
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
    <button type="button" className="copy-text" onClick={copy}>
      <span aria-live="polite">{done ? t('Copied', 'Copiado') : t('Copy', 'Copiar')}</span>
    </button>
  )
}
