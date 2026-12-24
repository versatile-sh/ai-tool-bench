/** The page of one test, without the language prefix. */
export const testPath = (suite: string, tool: string, test: string): string =>
  `/${suite}/${tool}/tests/${test}`
