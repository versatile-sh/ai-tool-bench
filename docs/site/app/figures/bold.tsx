import { Fragment } from 'react'

const NUMBER = /((?:US\$\s?|\$)?\d+(?:[.,]\d+)*(?:\s?%|×|\s(?:of|de)\s\d+(?:[.,]\d+)*|\sm?s\b)?)/u

/** A sentence with every number in it in bold; "10 of 12", "$0.12" and "9.1 s" are one number each. */
export const Bold = ({ children }: { children: string }) =>
  children
    .split(NUMBER)
    .map((part, index) =>
      index % 2 === 1 ? <b key={index}>{part}</b> : <Fragment key={index}>{part}</Fragment>,
    )
