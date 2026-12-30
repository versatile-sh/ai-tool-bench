import { Fragment } from 'react'
import { Link } from 'react-router'
import { IN_TEST, NOW } from '../../../src/next.ts'
import { State } from '../../figures/state.tsx'
import { useLanguage } from '../use-language.ts'
import type { InTest } from './data.server.ts'
import './next.css'

/** What is being tested now, one quiet row for each tool. It is no result, so it has no colour. */
export function TestedNow({ inTest: { tools, skills } }: { inTest: InTest }) {
  const { language, path } = useLanguage()
  if (tools.length + skills.length === 0) return null
  return (
    <section className="nx">
      <h2>{NOW[language]}</h2>
      {tools.length > 0 && (
        <ul>
          {tools.map(({ name, version, licence, url, does, asks, due }) => (
            <li key={name} className="k-card">
              <span className="nx-name">
                <a href={url}>{name}</a>{' '}
                <small>
                  {version}, {licence}
                </small>
              </span>
              <span>{[does, asks].flatMap((words) => words?.[language] ?? []).join(' ')}</span>
              <span className="nx-due">
                <State is="none">{IN_TEST[language]}</State>
                <small>{due[language]}</small>
              </span>
            </li>
          ))}
        </ul>
      )}
      {skills.length > 0 && (
        <p>
          <Link to={path('/skills')}>Skills</Link>:{' '}
          {skills.map(({ name, href }, at) => (
            <Fragment key={name}>
              {at > 0 && ', '}
              <Link to={path(href)}>{name}</Link>
            </Fragment>
          ))}
        </p>
      )}
    </section>
  )
}
