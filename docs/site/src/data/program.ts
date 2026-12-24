/** The name of our own program. Every text, address and file takes it from here: a new name is this one line. */
export const PROGRAM = 'Setsuzoku'

/** Its name as a command and in an address. */
export const PROGRAM_ID = PROGRAM.toLowerCase()

/** The page about it, without the language. */
export const PROGRAM_PAGE = `/${PROGRAM_ID}`

/** The addresses that its page had before; each one leads to it for good. */
export const PROGRAM_PAGES_BEFORE = ['/select', '/ketsu', '/renketsu']
