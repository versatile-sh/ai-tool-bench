import { useLanguage } from './use-language.ts'

/** The small word that says that we made it. */
export function OursMark() {
  const { t } = useLanguage()
  return <small> {t('ours', 'nosso')}</small>
}
