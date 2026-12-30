import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { decimal, int } from '../../../src/format.ts'
import { Command } from '../../kit/command.tsx'
import { Facts } from '../../kit/page.tsx'
import { Fold } from '../../figures/fold.tsx'
import { Panel } from '../../figures/panel.tsx'
import { useLanguage } from '../use-language.ts'
import type { Proof, ToolHead } from './data.server.ts'
import { NOT_RELEASED } from '../../../src/data/release.ts'

const OPEN = 8

type Language = ReturnType<typeof useLanguage>

const MEBI = 1024 ** 2

const sizeOf = (bytes: number, { language }: Language): string => {
  if (bytes < 1024) return `${int(language, bytes)} B`
  return bytes < MEBI
    ? `${decimal(language, bytes / 1024, 1)} KiB`
    : `${decimal(language, bytes / MEBI, 1)} MiB`
}

/** A long note reads better with one sentence on a line. */
const sentences = (text: string): ReactNode =>
  text.split(/(?<=[.!?]) (?=[\p{Lu}\d“"])/u).map((sentence) => <span key={sentence}>{sentence}</span>)

function Block({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="t-block k-card">
      <h3>{title}</h3>
      {children}
    </section>
  )
}

function Files({ proof }: { proof: Proof }) {
  const words = useLanguage()
  const { t, language } = words
  const kinds = [
    t('Every number of the test', 'Todos os números do teste'),
    t('How the test is set up', 'Como o teste é montado'),
    t('The same result as text', 'O mesmo resultado em texto'),
    t(
      'The record: price, time, checks and last message of every session',
      'O registro: preço, tempo, checagens e última mensagem de cada sessão',
    ),
  ]
  return (
    <ul className="t-files">
      {proof.files.map((file, index) => (
        <li key={file.path}>
          <a href={file.url}>{file.path}</a>
          <span>{file.bytes === undefined ? undefined : sizeOf(file.bytes, words)}</span>
          <small>{kinds[index]}</small>
          {file.sha256 && <code>sha256 {file.sha256}</code>}
        </li>
      ))}
      {proof.inputs.map((input) => (
        <li key={input.name}>
          {input.url ? <a href={input.url}>{input.name}</a> : <b>{input.name}</b>}
          <span>{input.kind === 'git' ? 'git' : undefined}</span>
          <small>
            {input.unreleased
              ? NOT_RELEASED[language]
              : t(
                  'Downloaded for the test, at this exact version',
                  'Baixado para o teste, nesta versão exata',
                )}
          </small>
          {input.pin && (
            <code>
              {input.kind === 'git' ? 'commit' : 'sha256'} {input.pin}
            </code>
          )}
        </li>
      ))}
    </ul>
  )
}

/** The first rows of a list, and the others behind one line. */
function Rows({ rows }: { rows: ReactNode[] }) {
  const { t } = useLanguage()
  const rest = rows.length - OPEN
  return (
    <>
      <ul className="t-texts">{rows.slice(0, OPEN)}</ul>
      {rest > 0 && (
        <Fold title={t(`Show ${rest} more`, `Mostrar mais ${rest}`)}>
          <ul className="t-texts">{rows.slice(OPEN)}</ul>
        </Fold>
      )}
    </>
  )
}

/** The work of whole jobs: the record of all sessions, then the folders of each job. */
function Work({ work }: { work: NonNullable<Proof['work']> }) {
  const { t, language } = useLanguage()
  const jobs = work.jobs.map(({ job, sides }) => (
    <li key={job}>
      <span>{job}</span>
      {sides.map(({ arm, url }, index) => {
        const side = index === 0 ? t('Without', 'Sem') : t('With', 'Com')
        return url ? (
          <a key={arm} href={url}>
            {side}
          </a>
        ) : (
          <span key={arm}>{side}: –</span>
        )
      })}
    </li>
  ))
  const record = work.record && (
    <li key="record">
      <a href={work.record}>{t('The record of all sessions', 'O registro de todas as sessões')}</a>
    </li>
  )
  return (
    <>
      <p>{work.words[language]}</p>
      <Rows rows={record ? [record, ...jobs] : jobs} />
    </>
  )
}

function Texts({ proof }: { proof: Proof }) {
  const { t, language, path } = useLanguage()
  if (proof.work) return <Work work={proof.work} />
  const rows = proof.texts.map((text) => (
    <li key={text.href}>
      <Link to={path(text.href)}>{text.item}</Link>
      {text.sides.map(({ arm, characters, published, sha256 }, index) => {
        const size = `${index === 0 ? t('Without', 'Sem') : t('With', 'Com')}: ${int(language, characters)}`
        const title = sha256 && `sha256 ${sha256}`
        return published ? (
          <a key={arm} href={`${path(text.href)}/raw/${arm}`} title={title}>
            {size}
          </a>
        ) : (
          <span key={arm} title={title}>
            {size}
          </span>
        )
      })}
    </li>
  ))
  const all = proof.texts.every(({ sides }) => sides.every(({ published }) => published))
  return (
    <>
      <p>
        {t(
          'The number is the length in characters. It opens the text as it came out; the name shows both sides together.',
          'O número é o tamanho em caracteres. Ele abre o texto como saiu; o nome mostra os dois lados juntos.',
        )}
        {!all &&
          t(
            ' A number without a link stands for a text that is not published; the name says why.',
            ' Um número sem link é de um texto que não é publicado; o nome diz por quê.',
          )}
      </p>
      <Rows rows={rows} />
    </>
  )
}

/** What a reader needs to check one test alone: the commands, the files, the raw texts and the limits. */
export function ProofPanel({ proof, head }: { proof: Proof; head: ToolHead }) {
  const { t, language } = useLanguage()
  const limits: [string, string][] = [
    [t('In general', 'Em geral'), proof.limits?.[language] ?? ''],
    [t('Cases that count apart', 'Casos que contam em separado'), proof.independent?.[language] ?? ''],
    [t('Provisional', 'Provisório'), proof.status.reasons.map((reason) => reason[language]).join(' ')],
  ]
  return (
    <Panel as="h2" tool={head.tool} title={proof.name[language]}>
      <Block title={t('Run it again', 'Rode de novo')}>
        {proof.replay.map(({ command, note }) => (
          <div key={command}>
            <Command
              text={command}
              copy={t('Copy the command', 'Copiar o comando')}
              copied={t('Copied', 'Copiado')}
            />
            {note && <p>{note[language]}</p>}
          </div>
        ))}
        <p>{proof.needs[language]}</p>
      </Block>
      <Block title={t('What came out', 'O que saiu')}>
        <Texts proof={proof} />
      </Block>
      <Block title={t('Files', 'Arquivos')}>
        <Files proof={proof} />
      </Block>
      <Block title={t('Limits', 'Limites')}>
        <Facts items={limits.filter(([, text]) => text).map(([name, text]) => [name, sentences(text)])} />
      </Block>
    </Panel>
  )
}
