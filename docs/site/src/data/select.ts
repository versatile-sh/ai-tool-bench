import calls from './select-calls.json'

/** Where our own tool is for everybody. Empty until it is public; then its button and its install line appear. */
export const REPOSITORY = ''

const RAW = 'https://raw.githubusercontent.com/'

/** What one types to install it, made from its address alone: the script in its repository. */
export const installLine = (repository: string): string =>
  `curl -fsSL ${repository.replace('https://github.com/', RAW)}/main/install.sh | sh`

/** One call that our own tool knows, by the test and the side that measured it; one without a test was never measured. */
export type Call = {
  call: string
  /** The tool that it goes to; a way without any tool has `plain` in its place. */
  tool?: string
  plain?: string
  /** The command that it stands in for, and the ending of the file where only that kind counts; a text for the start of a session has none. */
  typed?: string
  ending?: string
  test?: string
  side?: string
}

/** Every call that our own tool knows, made from its units by scripts/select-calls.ts. */
export const CALLS: Call[] = calls
