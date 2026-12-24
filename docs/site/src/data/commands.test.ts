import { describe, expect, test } from 'bun:test'
import { commandOf, flagOf } from './commands.ts'

const run = (raw: string, expert: string) => ({
  commands: { raw: `cd /inputs/floci && ${raw}`, 'expert-flags': `cd /inputs/floci && ${expert}` },
})

describe('commandOf', () => {
  test('keeps the program and the options that every example has', () => {
    const items = [run('grep -rn "Login" src', 'grep -rn "Login" src'), run('grep -n "return" a', 'x')]

    expect(commandOf(items, 'raw')).toBe('grep')
  })

  test('keeps the subcommand of git', () => {
    const items = [run('git diff HEAD~40 HEAD -- a.java', 'x'), run('git diff --stat HEAD~5 HEAD', 'x')]

    expect(commandOf(items, 'raw')).toBe('git diff')
  })

  test('leaves out the two lines that end the options of a call', () => {
    const items = [run('git diff abc HEAD -- a.yml', 'x'), run('git diff def HEAD -- b.yml', 'x')]

    expect(commandOf(items, 'raw')).toBe('git diff')
  })

  test('keeps an option that every example has', () => {
    expect(commandOf([run('wc -l a', 'x'), run('wc -l a b', 'x')], 'raw')).toBe('wc -l')
  })
})

describe('flagOf', () => {
  test('names the option that the examples add', () => {
    const items = [run('git status', 'mkdir /tmp/g && git status -sb')]

    expect(flagOf(items, 'raw', 'expert-flags')).toBe('git status -sb')
  })

  test('takes the most common option', () => {
    const items = [
      run('git diff HEAD -- a', 'git diff -U0 HEAD -- a'),
      run('git diff HEAD -- b', 'git diff -U0 HEAD -- b'),
      run('git diff --stat HEAD', 'git diff --numstat HEAD'),
    ]

    expect(flagOf(items, 'raw', 'expert-flags')).toBe('git diff -U0')
  })

  test('shows a file read from the input', () => {
    expect(flagOf([run('wc -l a/b', 'wc -l < a/b')], 'raw', 'expert-flags')).toBe('wc -l < file')
  })

  test('shows the command where only the folder differs', () => {
    expect(flagOf([run('ls -R src', 'cd src && ls -R')], 'raw', 'expert-flags')).toBe('ls -R')
  })

  test('says nothing where no example differs', () => {
    expect(flagOf([run('cat a', 'cat a')], 'raw', 'expert-flags')).toBeUndefined()
  })
})
