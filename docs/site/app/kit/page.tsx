import type { ReactNode } from 'react'
import './page.css'

/** The head of an inner page: the way back, its name, one sentence about it and a quiet line of facts. */
export function PageHead({
  back,
  name,
  say,
  children,
}: {
  back?: ReactNode
  name: ReactNode
  say?: ReactNode
  children?: ReactNode
}) {
  return (
    <header className="p-head">
      {back && <p className="p-back">{back}</p>}
      <h1>{name}</h1>
      {say && <p className="p-say">{say}</p>}
      {children && <div className="p-facts">{children}</div>}
    </header>
  )
}

/** One part of a page, in a card of its own: a thin title in the middle with its stroke, one sentence under it, and what it shows. */
export function Part({
  id,
  title,
  say,
  children,
}: {
  id: string
  title: ReactNode
  say?: ReactNode
  children: ReactNode
}) {
  return (
    <section className="p-part k-card" aria-labelledby={id}>
      <h2 className="k-titled" id={id}>
        {title}
      </h2>
      {say && <p className="p-say">{say}</p>}
      <div className="p-shown">{children}</div>
    </section>
  )
}
