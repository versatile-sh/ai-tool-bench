import { useState } from 'react'
import { useLanguage } from '../use-language.ts'
import './command.css'

/** One command to run, with a button that copies it and says so in place. */
export function Command({ label, text }: { label: string; text: string }) {
  const { t } = useLanguage()
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    await navigator.clipboard.writeText(text)
    setCopied(true)
    setTimeout(() => setCopied(false), 1600)
  }
  return (
    <div className="how-command">
      <p className="k-label">{label}</p>
      <div>
        <code>{text}</code>
        <button type="button" onClick={() => void copy()} aria-live="polite">
          <span key={String(copied)}>{copied ? t('Copied', 'Copiado') : t('Copy', 'Copiar')}</span>
        </button>
      </div>
    </div>
  )
}
