import { evalList } from '../../../src/data/evals.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { skillTest } from '../../../src/machine/skill.server.ts'
import { dueOn, NEXT, type Next } from '../../../src/next.ts'
import { people } from '../people/data.server.ts'

/** What is being tested now: each tool with the day of its result in words, each skill with its page. */
export type InTest = { tools: (Next & { due: Words })[]; skills: { name: string; href: string }[] }

/** The entries of the list that have no result; one is gone as soon as the site shows its result. */
export function inTest({ tools, skills } = NEXT, now = Date.now()): InTest {
  const measured = new Set(evalList().map(({ tool }) => tool))
  const pages = people().flatMap(({ id, skills: own }) =>
    own.map(({ name }) => ({ name, href: `/skills/${id}/${name}` })),
  )
  return {
    tools: tools
      .filter(({ name }) => !measured.has(name.toLowerCase()))
      .map((tool) => Object.assign({ due: dueOn(tool.day, now) }, tool)),
    skills: skills
      .filter((name) => !skillTest({ name }))
      .flatMap((name) => pages.filter((page) => page.name === name)),
  }
}
