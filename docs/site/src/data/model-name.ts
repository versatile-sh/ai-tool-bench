const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** A model id as a person writes it, such as Claude Haiku 5.5 or GPT-6.2 Sol. */
export const modelName = (model: string): string =>
  model
    .replace(/(?:[,;] (?:default|recorded|one side)| at the effort).*$/, '')
    .replace(
      /claude-([a-z]+)-(\d)(?:-(\d)(?!\d))?(?:-\d{8})?/g,
      (_, family: string, major: string, minor?: string) =>
        `Claude ${capital(family)} ${major}${minor ? `.${minor}` : ''}`,
    )
    .replace(
      /gpt-(\d+(?:\.\d+)?)-([a-z]+)/g,
      (_, version: string, name: string) => `GPT-${version} ${name === 'mini' ? name : capital(name)}`,
    )
