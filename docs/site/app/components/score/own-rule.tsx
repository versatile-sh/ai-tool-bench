import { OWN_RULE_AT } from '../../../src/data/own.ts'
import { useLanguage } from '../use-language.ts'

/** Why a cheaper result of our own program is yellow, with the rule behind it. */
export function OwnRule() {
  const { t } = useLanguage()
  return (
    <>
      {t(
        'Yellow, because for a tool of our own one right job fewer is enough.',
        'Amarelo, porque numa ferramenta nossa basta uma tarefa certa a menos.',
      )}{' '}
      <a className="k-link" href={OWN_RULE_AT}>
        {t('The rule', 'A regra')}
      </a>
    </>
  )
}
