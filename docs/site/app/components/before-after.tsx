import { int } from '../../src/format.ts'
import { Fold } from '../figures/fold.tsx'
import { countOver, type Line, type Page, type Stretch } from './before-after-pages.ts'
import { useLanguage } from './use-language.ts'
import './before-after.css'

function Row({ line: { runs, is, lang } }: { line: Line }) {
  const inside = runs.map(({ text, over, code }, index) => {
    if (code)
      return (
        <span key={index} className="ba-tick">
          {text}
        </span>
      )
    return over ? <mark key={index}>{text}</mark> : text
  })
  if (is === 'code') return <code>{inside}</code>
  return is === 'head' ? <strong lang={lang}>{inside}</strong> : <p lang={lang}>{inside}</p>
}

const Lines = ({ of }: { of: Line[] }) => of.map((line, index) => <Row key={index} line={line} />)

type Names = [before: string, after: string]

function Part({ of, names }: { of: Stretch; names: Names }) {
  const { t, language } = useLanguage()
  if (of.kind === 'gap')
    return <p className="ba-gap">{t('… the same on both sides', '… igual dos dois lados')}</p>
  if (of.kind === 'same')
    return (
      <div className="ba-pair" data-same>
        <div>
          <Lines of={of.lines} />
        </div>
        <div aria-hidden="true">
          <Lines of={of.lines} />
        </div>
      </div>
    )
  return (
    <div className="ba-pair">
      <div data-half="before">
        <small lang={language}>{names[0]}</small>
        <Lines of={of.before} />
      </div>
      <div data-half="after">
        <small lang={language}>{names[1]}</small>
        <Lines of={of.after} />
      </div>
    </div>
  )
}

const Parts = ({ of, names }: { of: Page; names: Names }) =>
  of.stretches.map((stretch, index) => <Part key={index} of={stretch} names={names} />)

/** Texts before and after, side by side, with the counted words marked; of several files the worst one is open. */
export function BeforeAfter({
  pages,
  before,
  after,
  counted,
  lost,
}: {
  pages: Page[]
  /** The name over the left side, when it is not just the text before. */
  before?: string
  /** The name over the right side: who wrote it. */
  after: string
  /** What the marked words are called, beside the name of each file when there are several. */
  counted?: string | undefined
  /** The files in which something got lost: the first of them is open. */
  lost?: Set<string>
}) {
  const { t, language } = useLanguage()
  const worst = pages.find(({ file }) => lost?.has(file)) ?? pages[0]
  const names: Names = [before ?? t('Before', 'Antes'), before ? after : t('After', 'Depois')]
  return (
    <div className="ba" lang="en">
      <div className="ba-pair ba-head" lang={language}>
        <strong>{names[0]}</strong>
        <strong>{after}</strong>
      </div>
      {pages.length === 1 && worst ? (
        <Parts of={worst} names={names} />
      ) : (
        pages.map((page) => {
          const [was, is] = countOver(page)
          return (
            <Fold
              key={page.file}
              open={page === worst}
              title={<code>{page.file}</code>}
              side={
                counted && (
                  <span className="ba-file" lang={language}>
                    {counted} {int(language, was)} → {int(language, is)}
                  </span>
                )
              }
            >
              <Parts of={page} names={names} />
            </Fold>
          )
        })
      )}
    </div>
  )
}
