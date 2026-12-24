import { useId, useState } from 'react'
import { questionFor, type Asked } from '../../src/ask.ts'
import './ask-ai.css'
import { useLanguage } from './use-language.ts'

/** Copies a question for the reader's own AI and shows what it copied. Without `about` it asks about every tool. */
export function AskAi({ about }: { about?: Asked }) {
  const { t, language } = useLanguage()
  const id = useId()
  const [copied, setCopied] = useState<boolean>()
  const question = questionFor(language, about)
  const copy = async () => {
    const done = await navigator.clipboard?.writeText(question).then(
      () => true,
      () => false,
    )
    setCopied(done ?? false)
  }
  return (
    <div className="ask-ai">
      <button type="button" popoverTarget={id} onClick={() => void copy()}>
        <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
          <path d="M2.5 3h11v8H8l-3.5 2.75V11h-2Z" />
        </svg>
        {t('Ask your AI', 'Pergunte à sua IA')}
      </button>
      <div id={id} popover="auto" role="status">
        {copied !== undefined && (
          <>
            <p>
              {copied
                ? t('Copied. Paste it into your AI:', 'Copiado. Cole na sua IA:')
                : t('Copy this into your AI:', 'Copie isto para a sua IA:')}
            </p>
            <blockquote>{question}</blockquote>
          </>
        )}
      </div>
    </div>
  )
}
