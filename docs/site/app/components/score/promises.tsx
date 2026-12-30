import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { CommandLine } from '../../figures/code.tsx'
import { Fold } from '../../figures/fold.tsx'
import { useLanguage } from '../use-language.ts'
import type { Promises } from './data.server.ts'
import { SamplePair } from './sample.tsx'
import { capital } from './words.ts'

/** What a broken promise looks like, by the way it is checked. */
const BROKE: Record<string, [string, string]> = {
  announced: [
    'cut part of the output and did not say where the rest is',
    'cortou parte da saída e não disse onde ler o resto',
  ],
  'not-longer': ['printed more than the command alone', 'imprimiu mais do que o comando sozinho'],
  'brought-back': [
    'cut part of the output and did not bring it back',
    'cortou parte da saída e não a trouxe de volta',
  ],
  identical: ['kept an output that is not the original one', 'guardou uma saída diferente da original'],
  'in-full': ['left part of the message out', 'deixou parte da mensagem de fora'],
  'exit-code': ['changed the exit code', 'mudou o código de saída'],
}

type Command = Promises['rows'][number]['broken'][number]

function Named({ command }: { command: Command }) {
  return command.code ? <CommandLine of={command.code} /> : command.name
}

function Example({
  example,
  check,
  name,
  kept,
}: {
  example: NonNullable<Promises['example']>
  check: string
  name: string
  kept: string
}) {
  const { t, path } = useLanguage()
  const broke = BROKE[check]
  return (
    <div className="s-promise-example">
      {broke && (
        <p>
          {t('Here', 'Aqui o')} {name} {t(broke[0], broke[1])}.
        </p>
      )}
      <Named command={example} />
      <SamplePair sample={example.sample} name={name} kept={kept} />
      {example.href && (
        <Link className="s-whole k-link" to={path(example.href)}>
          {t('Both whole outputs', 'As duas saídas inteiras')}
        </Link>
      )}
    </div>
  )
}

/** The promises one by one: how many were broken, and each with what the project says and where it failed. */
export function PromiseList({ promises, name, kept }: { promises: Promises; name: string; kept: string }) {
  const { t, language, path, copy } = useLanguage()
  const { rows, broken, example } = promises
  return (
    <section className="s-promises">
      <h3>
        {broken === 0 ? (
          <em data-tone="good">
            {t(
              `All ${int(language, rows.length)} promises held.`,
              `As ${int(language, rows.length)} promessas foram cumpridas.`,
            )}
          </em>
        ) : (
          <>
            <em data-tone="bad">
              {int(language, broken)} {t('of', 'de')} {int(language, rows.length)}
            </em>{' '}
            {t('promises were broken at least once.', 'promessas foram quebradas pelo menos uma vez.')}
          </>
        )}
      </h3>
      <ul>
        {rows.map((row, index) => {
          const failed = row.total - row.passed
          return (
            <li key={row.name}>
              <Fold
                open={index === 0 && example !== undefined}
                title={capital(copy.ledger.measures[row.name] ?? row.name)}
                side={
                  <span data-tone={failed > 0 ? 'bad' : 'good'}>
                    {failed > 0
                      ? t(
                          `broken in ${int(language, failed)} of ${int(language, row.total)}`,
                          `quebrada em ${int(language, failed)} de ${int(language, row.total)}`,
                        )
                      : t(
                          `held in all ${int(language, row.total)}`,
                          `cumprida em todos os ${int(language, row.total)}`,
                        )}
                  </span>
                }
              >
                <div className="s-promise">
                  <p>
                    <q lang="en">{row.quote}</q>{' '}
                    <a className="k-link" href={row.source}>
                      {t('where the project says it', 'onde o projeto promete')}
                    </a>
                  </p>
                  {index === 0 && example && (
                    <Example example={example} check={row.check} name={name} kept={kept} />
                  )}
                  {row.broken.length > 0 && (
                    <Fold title={t('Every command that broke it', 'Todos os comandos em que falhou')}>
                      <ul className="s-promise-broken">
                        {row.broken.map((command) => (
                          <li key={command.id}>
                            {command.href ? (
                              <Link to={path(command.href)}>
                                <Named command={command} />
                              </Link>
                            ) : (
                              <Named command={command} />
                            )}
                          </li>
                        ))}
                      </ul>
                    </Fold>
                  )}
                </div>
              </Fold>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
