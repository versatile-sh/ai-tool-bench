import { int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import { useClaude } from './claude.ts'
import type { HomeData } from './data.server.ts'
import { Copy } from '../copy.tsx'
import { Command } from './parts.tsx'

const VERIFY = 'go run ./cmd/aibench verify'

/** Who measured, on how much, and the command that measures it again. */
export function Trust({
  examples,
  repository,
  claude,
}: Pick<HomeData, 'examples' | 'repository' | 'claude'>) {
  const { t, language } = useLanguage()
  const done = useClaude(claude)
  const count = int(language, examples)
  return (
    <section className="hf-section" aria-labelledby="hf-trust">
      <header className="hf-head">
        <h2 id="hf-trust">{t('Why trust it', 'Por que confiar')}</h2>
        <p>
          {t(
            `We ran all ${count} examples ourselves and publish every text. You can run them again.`,
            `Nós mesmos rodamos os ${count} exemplos e publicamos cada texto. Você pode rodar de novo.`,
          )}
        </p>
      </header>
      <div className="hf-repeat">
        <Command>{VERIFY}</Command>
        <Copy text={VERIFY} />
      </div>
      <p className="hf-after">
        {done.ran &&
          t(
            `The tests with an AI took ${done.sessions} sessions with Claude. `,
            `Os testes com IA usaram ${done.sessions} sessões com o Claude. `,
          )}
        {t(
          'The text tests use no AI: no key, no account, no cost. ',
          'Os testes de texto não usam IA: sem chave, sem conta, sem custo. ',
        )}
        <a href={repository}>{t('Open source, MIT', 'Código aberto, MIT')}</a>
      </p>
    </section>
  )
}
