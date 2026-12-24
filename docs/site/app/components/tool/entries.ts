/** How many entries a list of tests shows: the tests of single commands stand together as one. */
export const entriesOf = (tests: { command?: unknown }[]): number =>
  tests.filter((test) => !test.command).length + (tests.some((test) => test.command) ? 1 : 0)
