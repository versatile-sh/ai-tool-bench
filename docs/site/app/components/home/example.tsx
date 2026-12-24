import { displayTool } from '../bench.tsx'
import type { LensExample } from '../lens/data.server.ts'
import { Lens } from '../lens/lens.tsx'
import { useLanguage } from '../use-language.ts'

/** One real command read with and without its tool, with a line that the visitor drags between the two. */
export function Example({ shown }: { shown: LensExample }) {
  const { t } = useLanguage()
  const name = displayTool(shown.tool)
  return (
    <section className="hf-section" aria-labelledby="hf-example">
      <header className="hf-head">
        <h2 id="hf-example">{t('One real example', 'Um exemplo de verdade')}</h2>
        <p>
          {t(
            `A test fails. Drag the line to see what Claude reads with ${name} and without it.`,
            `Um teste falha. Arraste a linha para ver o que o Claude lê com o ${name} e sem ele.`,
          )}
        </p>
      </header>
      <div className="hf-lens">
        <Lens example={shown} demo />
      </div>
    </section>
  )
}
