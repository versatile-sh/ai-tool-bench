import { Command as Copied } from '../../kit/command.tsx'
import { useLanguage } from '../use-language.ts'
import './command.css'

/** One command to run, under a few words that say what it does. */
export function Command({ label, text }: { label: string; text: string }) {
  const { t } = useLanguage()
  return (
    <div className="how-command">
      <p className="f-label">{label}</p>
      <Copied text={text} copy={t('Copy', 'Copiar')} copied={t('Copied', 'Copiado')} />
    </div>
  )
}
