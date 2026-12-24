import { newerWords, type Release } from '../../../src/data/release.ts'
import { int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import type { Choice, Told } from './data.server.ts'
import { OURS, RIVAL } from './words.ts'

/** The versions that a test used and, when one of them is not the newest, which one is. */
export function Versions({ release }: { release: Release }) {
  const { language } = useLanguage()
  const { tested, against } = release
  const newer = newerWords(OURS, release)
  return (
    <>
      <span>
        {[tested && `${OURS} ${tested}`, against?.tested && `${RIVAL} ${against.tested}`]
          .filter(Boolean)
          .join(' · ')}
      </span>
      {newer && <span>{newer[language]}</span>}
    </>
  )
}

/** How a test was done and what it leaves open, with the way to its file and its numbers. */
export function How({ told }: { told: Told }) {
  const { t, language } = useLanguage()
  const { how, open, proof } = told
  return (
    <details>
      <summary>{t('How it was measured', 'Como foi medido')}</summary>
      <div className="vxc-how">
        {how && <p>{how[language]}</p>}
        {open && <p>{open[language]}</p>}
        <p>
          <a href={proof.test}>{t('The test, line by line', 'O teste, linha por linha')}</a>
          <a href={proof.numbers}>{t('Every number', 'Todos os números')}</a>
        </p>
      </div>
    </details>
  )
}

/** Why the test of speed has fewer repositories than the list. */
export function Why({ kept, choice }: { kept: number; choice: Choice }) {
  const { t, language } = useLanguage()
  const [some, all, out, broken, old, failed, differed, nothing] = [
    kept,
    choice.all,
    choice.out,
    choice.broken,
    choice.old,
    choice.failed,
    choice.differed,
    choice.nothing,
  ].map((value) => int(language, value))
  return (
    <details>
      <summary>{t(`Why ${some} of ${all}?`, `Por que ${some} de ${all}?`)}</summary>
      <p className="vxc-how">
        {t(
          `${out} were left out before the test: ${broken} whose code does not build on the test machine, ${old} with a configuration for the old version 1 of ${RIVAL}, and ${failed} where both linters fail. An earlier check of the same versions found other build errors in ${differed} and nothing to compare in ${nothing}. These are all among the ${out}.`,
          `${out} ficaram de fora antes do teste: ${broken} com código que não compila na máquina de teste, ${old} com configuração para a antiga versão 1 do ${RIVAL} e ${failed} em que os dois linters falham. Uma checagem anterior das mesmas versões achou outros erros de compilação em ${differed} e nada para comparar em ${nothing}. Todos esses estão entre os ${out}.`,
        )}
      </p>
    </details>
  )
}
