import type { ReactNode } from 'react'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { Fold } from '../../figures/fold.tsx'
import { Panel } from '../../figures/panel.tsx'
import { vars } from '../../kit/cx.ts'
import { useLanguage } from '../use-language.ts'
import { Versions } from './about.tsx'
import type { Compared, Findings } from './data.server.ts'
import { Repository } from './every.tsx'
import { builtOf, kindsOf, nameOf, type Kind } from './kinds.ts'
import { OURS, RIVAL } from './words.ts'

function Reason({ kind }: { kind: Kind }) {
  const { language } = useLanguage()
  const { end, broken, name, rows, parts } = kind
  return (
    <Fold
      name="vxc-reasons"
      title={
        <>
          <i data-end={end} data-broken={broken || undefined} aria-hidden="true" />
          <b>{int(language, rows.length)}</b> {name[language]}
        </>
      }
    >
      {parts.map(({ says, rows: some }) => (
        <section key={says.en}>
          <p>
            {parts.length > 1 && <b>{int(language, some.length)} </b>}
            {says[language]}
          </p>
          <ul>
            {some.map(({ id }) => (
              <li key={id}>
                <Repository id={id} />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </Fold>
  )
}

const TENTHS = 1000

/** The share of equal repositories, never rounded up to all of them. */
const shareOf = (language: LanguageId, equal: number, all: number): string =>
  new Intl.NumberFormat(language === 'en' ? 'en' : 'pt-BR', {
    style: 'percent',
    maximumFractionDigits: 1,
  }).format(Math.floor((equal / all) * TENTHS) / TENTHS)

/** Whether vxc reports what golangci-lint reports: the share of the repositories that build, then a dot for each one of the list. */
export function Same({ findings, children }: { findings: Findings; children: ReactNode }) {
  const { t, language } = useLanguage()
  const { rows, release } = findings
  const kinds = kindsOf(rows)
  const built = builtOf(rows)
  const [equal, all, found, shared] = [built.equal, built.all, built.findings, built.shared].map((value) =>
    int(language, value),
  )
  return (
    <Panel foot={<Versions release={release} />}>
      <div className="vxc-same">
        <div>
          <h2>{t('Same findings', 'Mesmos avisos')}</h2>
          <p className="vxc-factor" data-tone={built.equal === built.all ? 'good' : undefined}>
            <b>{shareOf(language, built.equal, built.all)}</b>
          </p>
        </div>
        <p className="vxc-meaning">
          <b>
            {t(`${equal} of ${all} repositories that build`, `${equal} de ${all} repositórios que compilam`)}
          </b>
          {built.shared === built.findings
            ? t(`${found} findings, the same to the letter`, `${found} avisos, iguais ao pé da letra`)
            : t(
                `${shared} of ${found} findings the same to the letter`,
                `${shared} de ${found} avisos iguais ao pé da letra`,
              )}
        </p>
        <p className="vxc-dots" aria-hidden="true">
          {kinds.flatMap((kind) =>
            kind.rows.map(({ id }) => (
              <i key={id} title={id} data-end={kind.end} data-broken={kind.broken || undefined} />
            )),
          )}
        </p>
        <ul className="vxc-reasons" style={vars({ '--kinds': kinds.length })}>
          {kinds.map((kind) => (
            <li key={kind.end + kind.broken}>
              <Reason kind={kind} />
            </li>
          ))}
        </ul>
      </div>
      <div className="vxc-more">{children}</div>
    </Panel>
  )
}

function Amounts({ values }: { values?: [number, number] }) {
  const { language } = useLanguage()
  return [0, 1].map((side) => (
    <td key={side} className="vxc-amount">
      {values?.[side] === undefined ? '' : int(language, values[side])}
    </td>
  ))
}

/** Every repository with what both linters reported, closed until somebody asks. The ones that are not equal come first. */
export function EveryFinding({ rows }: { rows: Compared[] }) {
  const { t, language } = useLanguage()
  const count = int(language, rows.length)
  const [findings, errors] = [t('Findings', 'Avisos'), t('Build errors', 'Erros de compilação')]
  return (
    <Fold title={t(`All ${count} repositories`, `Os ${count} repositórios`)}>
      <table className="vxc-table">
        <thead>
          <tr>
            <th scope="col">{t('Repository', 'Repositório')}</th>
            {[findings, errors].flatMap((name) =>
              [RIVAL, OURS].map((linter) => (
                <th key={name + linter} scope="col" className="vxc-amount">
                  {name} {linter}
                </th>
              )),
            )}
            <th scope="col" className="vxc-amount">
              {t('In both lists', 'Nas duas listas')}
            </th>
            <th scope="col">{t('Result', 'Resultado')}</th>
          </tr>
        </thead>
        <tbody>
          {rows
            .toSorted((a, b) => Number(a.end === 'equal') - Number(b.end === 'equal'))
            .map((row) => (
              <tr key={row.id}>
                <th scope="row">
                  <Repository id={row.id} />
                </th>
                <Amounts values={row.findings} />
                <Amounts values={row.errors} />
                <td className="vxc-amount">{row.both === undefined ? '' : int(language, row.both)}</td>
                <td data-side={row.end === 'different' ? 'lose' : undefined}>{nameOf(row)[language]}</td>
              </tr>
            ))}
        </tbody>
      </table>
    </Fold>
  )
}
