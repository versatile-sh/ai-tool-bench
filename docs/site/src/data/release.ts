import type { Case } from './model.ts'
import type { Words } from './status.ts'
import { recordedVersion, versionOf } from './version.ts'

/** The release of the tool that a test used and the newest one on the day the case was checked. */
export type Release = {
  tested?: string
  newest?: string
  /** The tested program becomes public with a later release, so a page says that in place of its version. */
  unreleased?: true
  /** The tool it was measured against, when that one has releases too. */
  against?: { name: string; tested?: string; newest?: string }
}

/** What stands in place of the address and the version of a program that nobody can get yet. */
export const NOT_RELEASED: Words = { en: 'not released yet', 'pt-br': 'ainda não lançado' }

const NUMBER = /\bversion (\d+)\b|\b(\d+\.\d+(?:\.\d+)?)\b/g

const highestIn = (text: string): string | undefined =>
  [...text.matchAll(NUMBER)]
    .map((found) => found[1] ?? found[2] ?? '')
    .toSorted(compareReleases)
    .at(-1)

/** Orders two release numbers; a part that is missing counts as zero. */
export function compareReleases(a = '', b = ''): number {
  const [x, y] = [a.split('.').map(Number), b.split('.').map(Number)]
  for (let at = 0; at < 3; at += 1) {
    const gap = (x[at] ?? 0) - (y[at] ?? 0)
    if (gap !== 0) return gap
  }
  return 0
}

/** The recorded version, with the newer releases as the sentence "Version tested: ..." of the case names them. */
export function releaseOf(entry: Case): Release {
  if (entry.publicWith) return { tested: versionOf(entry), unreleased: true }
  const said = (entry.declared?.limits ?? entry.limits)?.split('Version tested: ')[1]
  if (!said) return { tested: versionOf(entry) }
  const read = releaseIn(said)
  const recorded = recordedVersion(entry)
  return recorded ? { ...read, tested: recorded } : read
}

/** The same from the words that follow "Version tested: ". */
export function releaseIn(said: string): Release {
  const [clause = '', other] = (said.split(/;|\. /)[0] ?? '').split(' against ')
  const tested = highestIn(clause)
  const pair = said.match(/newest releases on \d+ \w+ \d{4} are \S+ (\d+(?:\.\d+)+) and \S+ (\d+(?:\.\d+)+)/)
  if (other) {
    const against = { name: other.split(' ')[0] ?? '', tested: highestIn(other), newest: pair?.[2] }
    return { tested, newest: pair?.[1], against }
  }
  const newest =
    said.match(/newest release on \d+ \w+ \d{4} is (\d+(?:\.\d+)+)/)?.[1] ??
    said.match(/same file is in (\d+(?:\.\d+)+), the newest release/)?.[1] ??
    (/, the newest release on/.test(said) ? tested : undefined)
  return { tested, newest }
}

/** Names the newest release of every side that a test used an older one of; nothing when it used the newest. */
export function newerWords(tool: string, { tested, newest, against }: Release): Words | undefined {
  const [first, second] = [{ name: tool, tested, newest }, { ...against }].filter(
    (side) => side.tested && side.newest && compareReleases(side.tested, side.newest) !== 0,
  )
  if (!first) return undefined
  return second
    ? {
        en: `The newest releases are ${first.name} ${first.newest} and ${second.name} ${second.newest}.`,
        'pt-br': `As versões mais novas são ${first.name} ${first.newest} e ${second.name} ${second.newest}.`,
      }
    : {
        en: `The newest ${first.name} is ${first.newest}.`,
        'pt-br': `A versão mais nova do ${first.name} é a ${first.newest}.`,
      }
}

/** The line a block shows about its version: which one it is and, when it is not the newest, which is. */
export function releaseWords(
  tool: string,
  { tested, newest, unreleased, against }: Release,
): Words | undefined {
  if (unreleased) return { en: `${tool}, ${NOT_RELEASED.en}`, 'pt-br': `${tool}, ${NOT_RELEASED['pt-br']}` }
  if (tested && against?.tested) {
    const newer = newerWords(tool, { tested, newest, against })
    return {
      en: [`${tool} ${tested} against ${against.name} ${against.tested}.`, newer?.en ?? ''].join(' ').trim(),
      'pt-br': [`${tool} ${tested} contra ${against.name} ${against.tested}.`, newer?.['pt-br'] ?? '']
        .join(' ')
        .trim(),
    }
  }
  if (!newest) return tested ? { en: `${tool} ${tested}`, 'pt-br': `${tool} ${tested}` } : undefined
  if (!tested)
    return {
      en: `An older ${tool}, with no version number. The newest release is ${newest}.`,
      'pt-br': `Uma versão antiga do ${tool}, sem número. A mais nova é a ${newest}.`,
    }
  return compareReleases(tested, newest) === 0
    ? { en: `${tool} ${tested}, the newest release`, 'pt-br': `${tool} ${tested}, a versão mais nova` }
    : {
        en: `${tool} ${tested}. The newest release is ${newest}.`,
        'pt-br': `${tool} ${tested}. A versão mais nova é a ${newest}.`,
      }
}
