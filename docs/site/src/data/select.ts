/** Where the code of our own tool is for everybody; empty as long as nobody else can read it. */
const REPOSITORY = 'https://github.com/versatile-sh/setsuzoku'

/** Whether its first release is out. Before that one builds it, and after that one line installs it. */
const RELEASED = true

/** Where one gets our own tool today. */
export type Source = { repository: string; released: boolean }

export const SOURCE: Source = { repository: REPOSITORY, released: RELEASED }

/** The address of its own: a terminal gets the installer there, and a browser the page. */
export const INSTALL_HOST = 'setsuzoku.versatile.sh'
export const installScript = (repository: string): string =>
  `${repository.replace('https://github.com/', 'https://raw.githubusercontent.com/')}/main/install.sh`

/** What one types to install it. */
export const INSTALL_LINE = `curl -fsSL https://${INSTALL_HOST} | sh`

/** Where a call stands today: it is on, it asks a person first, it lacks the last proof, or it is off. */
export type Standing = 'on' | 'asks' | 'waits' | 'off'
