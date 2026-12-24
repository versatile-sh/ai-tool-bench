import { Link } from 'react-router'
import { int, percent } from '../../../src/format.ts'
import { CommandLine, State, type Tone } from '../../kit/index.tsx'
import { COLOURS } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { CommandRow } from './commands.server.ts'

const toneOf = (tone: CommandRow['tone']): Tone | undefined => tone && COLOURS[tone]

/** What a plain option of the command reaches without losing anything, or why there is nothing to say. */
function Option({ row }: { row: CommandRow }) {
  const { t, language } = useLanguage()
  return (
    <span data-cell="flag">
      <i>{t('A plain option: ', 'Opção do próprio comando: ')}</i>
      {row.flag ? (
        <>
          <CommandLine of={row.flag.command} prompt={false} />{' '}
          <b data-tone={toneOf(row.flag.tone)}>{percent(language, row.flag.change)}</b>
        </>
      ) : (
        <span className="t-none">
          {row.tried ? t('none helps', 'nenhuma ajuda') : t('we did not test one', 'não testamos uma')}
        </span>
      )}
    </span>
  )
}

function Row({ row, to, name, options }: { row: CommandRow; to: string; name: string; options: boolean }) {
  const { t, language } = useLanguage()
  const [without, own] = row.sides
  const { count, of } = row.lost
  return (
    <li>
      <Link to={to} prefetch="intent">
        <span className="t-cmds-name">
          <CommandLine of={row.command} prompt={false} />
        </span>
        <span data-cell="without">
          <i>{t('without ', 'sem ')}</i>
          {int(language, without.value)}
        </span>
        <span data-cell="with">
          <i>{t(`with ${name} `, `com ${name} `)}</i>
          {int(language, own.value)}
        </span>
        <b data-cell="change" data-tone={toneOf(row.tone)}>
          {percent(language, row.change)}
        </b>
        <span data-cell="lost">
          {count > 0 ? (
            <State is="bad">
              {t(
                `loses ${int(language, count)} of ${int(language, of)} ${row.kept.en}`,
                `perde ${int(language, count)} de ${int(language, of)} ${row.kept['pt-br']}`,
              )}
            </State>
          ) : (
            <State is="good">{t('nothing lost', 'nada se perde')}</State>
          )}
        </span>
        {options && <Option row={row} />}
      </Link>
    </li>
  )
}

/** A tool that works command by command, one row for each: what there is to read, what gets lost and what else helps. */
export function Commands({ rows, name, home }: { rows: CommandRow[]; name: string; home: string }) {
  const { t, path } = useLanguage()
  const options = rows.some((row) => row.tried)
  return (
    <section className="t-commands" aria-labelledby="t-commands" data-options={options || undefined}>
      <header>
        <h3 id="t-commands">{t('Command by command', 'Comando por comando')}</h3>
        <p>
          {t(
            `What there is to read, in tokens, without and with ${name}.`,
            `O que há para ler, em tokens, sem e com o ${name}.`,
          )}
          {options &&
            t(
              ' A plain option is one the command already has, and it loses nothing.',
              ' A opção é uma que o próprio comando já tem, e não perde nada.',
            )}
        </p>
      </header>
      <p className="t-cmds-head" aria-hidden="true">
        <span>{t('Command', 'Comando')}</span>
        <span data-cell="without">{t('Without', 'Sem')}</span>
        <span data-cell="with">{t('With', 'Com')}</span>
        <span data-cell="change">{t('Change', 'Muda')}</span>
        <span data-cell="lost">{t('What gets lost', 'O que se perde')}</span>
        {options && (
          <span data-cell="flag">{t('Without losing, with an option', 'Sem perder, com uma opção')}</span>
        )}
      </p>
      <ul>
        {rows.map((row) => (
          <Row key={row.id} row={row} to={path(`${home}/${row.id}`)} name={name} options={options} />
        ))}
      </ul>
    </section>
  )
}
