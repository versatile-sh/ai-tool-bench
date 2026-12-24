import { existsSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import type { Suite } from '../suites.ts'
import type { Case } from './model.ts'
import { folderTo, linkTo, type ProofLink } from './proof.server.ts'
import type { Words } from './status.ts'

const homeOf = (suite: Suite, { id }: Case): string => `${suite.cases}/${id}`

const holds = (path: string): boolean => existsSync(join(dataRoot(), path))

const foldersIn = (path: string): string[] =>
  holds(path)
    ? readdirSync(join(dataRoot(), path), { withFileTypes: true })
        .filter((entry) => entry.isDirectory())
        .map(({ name }) => name)
    : []

/** The folders with what the AI changed and what the checks said, for each job of a test and each side of it. */
export type Folders = Record<string, Record<string, string>>

/** What the repository keeps of the sessions of a test, and the words for it. */
export type Work = { words: Words; record?: ProofLink; folders: Folders }

function foldersOf(suite: Suite, entry: Case): Folders {
  const home = `${homeOf(suite, entry)}/proof`
  const jobs = new Set(entry.items.map(({ id }) => id))
  return Object.fromEntries(
    foldersIn(home)
      .filter((job) => jobs.has(job))
      .map((job) => [
        job,
        Object.fromEntries(
          foldersIn(`${home}/${job}`).map((side) => [side, folderTo(suite, `${home}/${job}/${side}`)]),
        ),
      ]),
  )
}

const NOTHING: Words = {
  en: 'This repository holds no copy of what each side wrote in each job, only the numbers.',
  'pt-br': 'Este repositório não guarda cópia do que cada lado escreveu em cada tarefa, só os números.',
}
const MESSAGES: Words = {
  en: 'The last message of every session is in the record, in the field “reply”.',
  'pt-br': 'A última mensagem de cada sessão está no registro, no campo “reply”.',
}
const CHANGES: Words = {
  en: 'What the AI changed, and what each check said, is in one folder for each job and side.',
  'pt-br': 'O que a IA mudou, e o que cada checagem disse, está em uma pasta por tarefa e lado.',
}
const NO_FOLDER: Words = {
  en: 'Where there is no folder, the record says why.',
  'pt-br': 'Onde não há pasta, o registro diz por quê.',
}
const NO_LOG: Words = {
  en: 'The full log is not published, because it holds lines about our account.',
  'pt-br': 'O log completo não é publicado, porque tem linhas sobre a nossa conta.',
}

function wordsOf(entry: Case, folders: Folders): Words {
  const some = Object.keys(folders).length > 0
  const all = entry.items.every(({ id }) => entry.arms.every(({ name }) => folders[id]?.[name]))
  const said = [MESSAGES, ...(some ? [CHANGES] : []), ...(some && !all ? [NO_FOLDER] : []), NO_LOG]
  return {
    en: said.map(({ en }) => en).join(' '),
    'pt-br': said.map((words) => words['pt-br']).join(' '),
  }
}

/** Where the work of the sessions of a test stands; nothing for a test that shows its texts. No result names these files, so each call looks. */
export function workOf(suite: Suite, entry: Case): Work | undefined {
  if (entry.items.some(({ texts }) => Object.keys(texts).length > 0)) return undefined
  const path = `${homeOf(suite, entry)}/recording.json`
  if (!holds(path)) return { words: NOTHING, folders: {} }
  const folders = foldersOf(suite, entry)
  return { words: wordsOf(entry, folders), record: linkTo(suite, path), folders }
}
