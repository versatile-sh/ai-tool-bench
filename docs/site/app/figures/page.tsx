import type { ComponentProps, ReactNode } from 'react'
import { PageHead as KitPageHead, Part as KitPart } from '../kit/page.tsx'
import './page.css'

/** The head of an inner page, with a quiet line of facts under its sentence. */
export function PageHead({ children, ...rest }: ComponentProps<typeof KitPageHead>) {
  return <KitPageHead {...rest}>{children && <div className="p-facts">{children}</div>}</KitPageHead>
}

/** One part of a page in a card of its own, with the title and the sentence of the kit. */
export function Part({
  children,
  ...rest
}: {
  id: string
  title: ReactNode
  say?: ReactNode
  children: ReactNode
}) {
  return (
    <KitPart {...rest} className="k-card">
      <div className="p-shown">{children}</div>
    </KitPart>
  )
}
