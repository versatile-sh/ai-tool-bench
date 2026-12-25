/** Where the code of our own tool is for everybody; empty as long as nobody else can read it. */
const REPOSITORY = 'https://github.com/versatile-sh/setsuzoku'

/** Whether its first release is out. Before that one builds it, and after that one line installs it. */
const RELEASED = true

/** Where one gets our own tool today. */
export type Source = { repository: string; released: boolean }

export const SOURCE: Source = { repository: REPOSITORY, released: RELEASED }

const RAW = 'https://raw.githubusercontent.com/'

/** What one types to install it, made from its address alone: the script in its repository. */
export const installLine = (repository: string): string =>
  `curl -fsSL ${repository.replace('https://github.com/', RAW)}/main/install.sh | sh`

/** Where a call stands today: it is on, it asks a person first, it lacks the last proof, or it is off. */
export type Standing = 'on' | 'asks' | 'waits' | 'off'
