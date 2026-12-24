import { briefFor } from '../../../src/data/briefs.server.ts'
import { ledger } from '../../../src/data/ledger.server.ts'
import { proofOf } from '../../../src/data/proof.server.ts'
import { releaseOf, type Release } from '../../../src/data/release.ts'
import type { Words } from '../../../src/data/status.ts'
import { portugueseOf } from '../../../src/i18n/portuguese.ts'
import { suiteById } from '../../../src/suites.ts'
import { MEASURED } from '../results/kinds.ts'
import { foundIn, readingOf, type Found, type Reading } from '../results/list.server.ts'

export const TASKS = ['cold', 'edit', 'rerun'] as const

export type TaskId = (typeof TASKS)[number]

/** One repository of a task: what golangci-lint used and what vxc used, and whether both found the same. */
export type Row = { id: string; time: [number, number]; memory: [number, number]; same: boolean }

/** How the repositories were chosen: all on the list, those left out and why, and what an earlier check found in them. */
export type Choice = {
  all: number
  out: number
  broken: number
  old: number
  failed: number
  differed: number
  nothing: number
}

/** What stands behind a test: the versions it used, how it was done, what it leaves open and where its numbers are. */
export type Told = {
  release: Release
  how?: Words
  open?: Words
  proof: { test: string; numbers: string }
}

/** One task that both linters did on the same repositories. */
export type Race = Told & { id: TaskId; time: Reading; memory: Reading; rows: Row[]; choice?: Choice }

/** How one repository ended: both lists equal to the letter, different, or nothing that could be compared. */
export type End = 'equal' | 'different' | 'nothing'

/** One repository with what both linters reported, golangci-lint first, and how much of it is in both lists. */
export type Compared = {
  id: string
  end: End
  /** What the result says about it, such as why there was nothing to compare. */
  note?: Words
  findings?: [number, number]
  errors?: [number, number]
  both?: number
}

/** The check of the findings, for every repository of the list. */
export type Findings = Told & { rows: Compared[] }

const EARLIER =
  /all (\d+) repositories found equal lists of findings in \d+, other build errors in (\d+) and nothing to compare in (\d+); these \d+ are among the (\d+)/

const LEFT_OUT = /(\d+) whose code does not compile .*?, (\d+) with a configuration for version 1/

function choiceIn(limits = '', tasks = ''): Choice | undefined {
  const [earlier, left] = [limits.match(EARLIER), tasks.match(LEFT_OUT)]
  if (!earlier || !left) return undefined
  const [all = 0, differed = 0, nothing = 0, out = 0] = earlier.slice(1).map(Number)
  const [broken = 0, old = 0] = left.slice(1).map(Number)
  return { all, out, broken, old, failed: out - broken - old, differed, nothing }
}

function toldOf({ group, entry }: Found): Told | undefined {
  const suite = suiteById(group.suite)
  if (!suite) return undefined
  const words = briefFor(group.id)
  return {
    release: releaseOf(entry),
    how: words?.how,
    open: words?.open,
    proof: {
      test: proofOf(suite, `${suite.cases}/${group.id}/case.toml`).url,
      numbers: proofOf(suite, `${suite.results}/${group.id}.json`).url,
    },
  }
}

function rowsOf({ entry, side, reference, line }: Found): Row[] {
  const both = (values: Record<string, number> | undefined): [number, number] | undefined => {
    const [before, after] = [values?.[reference.arm], values?.[side.arm]]
    return before && after ? [before, after] : undefined
  }
  const [clock = '', peak = ''] = [MEASURED.time, MEASURED.memory].map((names) =>
    names.find((name) => entry.metrics.some((metric) => metric.name === name)),
  )
  return entry.items.flatMap((item) => {
    const [time, memory] = [both(item.metrics[clock]), both(item.metrics[peak])]
    const check = item.outcomes[line.qualityName ?? '']?.[side.arm]
    return time && memory && check ? [{ id: item.id, time, memory, same: check.passed === check.total }] : []
  })
}

function raceOf(id: TaskId, found: Found): Race[] {
  const { entry } = found
  const [time, memory, told] = [readingOf(found, 'time'), readingOf(found, 'memory'), toldOf(found)]
  if (!time || !memory || !told) return []
  return [
    {
      ...told,
      id,
      time,
      memory,
      rows: rowsOf(found).toSorted((a, b) => b.time[0] - a.time[0]),
      choice: choiceIn(entry.declared?.limits ?? entry.limits, entry.harness.tasks),
    },
  ]
}

const foundOf = (wanted: (id: string) => boolean): Found[] =>
  ledger(new URLSearchParams())
    .groups.filter(({ id, tool }) => tool === 'vxc' && wanted(id))
    .flatMap(foundIn)

const CHECK = 'same findings'

function comparedIn({ entry, side, reference }: Found): Compared[] {
  const both = (values?: Record<string, number>): [number, number] | undefined => {
    const [before, after] = [values?.[reference.arm], values?.[side.arm]]
    return before === undefined || after === undefined ? undefined : [before, after]
  }
  return entry.items
    .map(({ id, note, metrics, outcomes }): Compared => {
      const check = outcomes[CHECK]?.[side.arm]
      return {
        id,
        end: check ? (check.passed === check.total ? 'equal' : 'different') : 'nothing',
        note: note ? { en: note, 'pt-br': portugueseOf(note) ?? note } : undefined,
        findings: both(metrics['findings']),
        errors: both(metrics['build errors']),
        both: both(metrics['found by both'])?.[1],
      }
    })
    .toSorted((a, b) => (b.findings?.[0] ?? 0) - (a.findings?.[0] ?? 0) || a.id.localeCompare(b.id))
}

/** Whether both linters report the same about every repository of the list, once that check has a result. */
export function findings(): Findings | undefined {
  const [found] = foundOf((id) => id === 'vxc-findings')
  const told = found && toldOf(found)
  return found && told && { ...told, rows: comparedIn(found) }
}

/** The tasks of vxc that have results, in the order of a working day: first check, after an edit, nothing changed. */
export function races(): Race[] {
  return TASKS.flatMap((task) =>
    foundOf((id) => id === `vxc-lint-${task}`).flatMap((found) => raceOf(task, found)),
  )
}
