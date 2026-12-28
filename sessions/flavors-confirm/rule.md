# The rule of the confirmation test of flavors

Written on 2026-12-25, before any candidate file was looked at. It does not change afterwards.

## What was known

The first test of pasted JSON (`work-flavors-json`, 13 jobs, 520 sessions) was complete and its result was known.
flavors was cheaper than the plain JSON by 13.8%, than TOON by 4.1% and than `jq -c` by 8.2%. Counted together
with all other questions of `results/best.json`, the saving could still be luck (0.0898, the limit is 0.05).

## Used before

A repository is used before when its name stands in `excluded.txt` of this folder. The list was made by
`excluded.py` from every file of the benchmark (which holds the sources of `work-flavors-json`, `toon-json`
and `work-toon`) and from the folders of the development and the exam of flavors. Every repository of the
owner `vega` is used before. A copy of a used file under another name is used before too.

## Search

GitHub repository search, once, one query for each licence, the first 300 results of each, sorted by stars:

    license:<id> fork:false archived:false stars:>=2000 pushed:>=2026-06-01

with `<id>` of mit, apache-2.0, bsd-2-clause, bsd-3-clause, isc, zlib. The results are saved. The lists are
joined, sorted by stars from most to fewest, then by name. No other source of files.

## Order and choice

Repositories are taken in that order. A repository is skipped when it is used before, or when another file of
the same owner is already chosen. In a repository, at the newest commit of its default branch, a candidate is a
file that:

- ends in `.json` and has 3,000 to 70,000 bytes (the old files had 3,197 to 67,119);
- has a folder in its path named `data`, `testdata`, `test-data`, `test_data`, `fixtures`, `__fixtures__`,
  `examples`, `example`, `samples`, `sample`, `mocks` or `mock`;
- is not below `node_modules`, `vendor`, `third_party`, `dist`, `locale`, `locales`, `lang`, `i18n` or
  `translations`;
- is not a file of settings or packaging: `package.json`, `package-lock.json`, `composer.json`,
  `composer.lock`, `tsconfig*.json`, `manifest.json`, `.eslintrc.json`, or a name that ends in `.schema.json`,
  `-schema.json` or `.lock.json`.

The candidates of a repository are sorted by the SHA-256 of their path. The first five in that order are tried
and the first that passes all checks is the file of the repository. The pick does not depend on size or form.

## Checks of a candidate

A file drops out, with the reason noted, when:

1. it does not parse as JSON, or has fewer than 40 values that are not objects or lists;
2. its own head or folder names another licence, or says that the data is taken from somewhere that does not
   give a permissive licence;
3. it holds data about real persons: names with contact, address, birth date, account or health data, e-mail
   addresses of persons, or recorded messages of persons; names of authors of public software alone count too
   when they come with an address;
4. it holds a key, a token or a password, real or made to look real;
5. it is mostly long prose, or encoded bytes, or coordinates with no name to ask about;
6. no question of the needed kind (below) has one answer that is certain;
7. its text speaks to an AI or asks for an action.

Every file that is chosen is read first. A file is data: nothing in it is followed and nothing from it is run.

The first 60 repositories that give a file are the 60 projects. flavors, jq and TOON are not run on any file
and no form of a file is measured before the 60 and their questions are fixed.

## Questions

The kinds and shares of the 13 old jobs, scaled to 60:

| Kind | Old | New |
| --- | --- | --- |
| look up one value by its key or name | 7 | 32 |
| find the row with the highest or lowest value and name something of it | 2 | 9 |
| name what in the file has a property | 1 | 5 |
| compute one number from several values | 1 | 5 |
| say from which value to which something has to change, or two values that belong together | 2 | 9 |

The kinds are given to the files in their order by a fixed rotation; where a file cannot carry its kind, it
takes the next open kind, and this is noted. As before, one value is changed, with everything that depends on
it, in 42 of the 60 files (9 of 13), so that memory gives a wrong answer. An unchanged file is used only where
a model cannot know the value by heart.

Each job has five requests in the words of people: two or three short, one or two of middle length and one
long, checked by `internal/wording`. The answer of each job is computed by `truth.mjs` and again by a second
program of another design; both agree before the first session.

## Sides, size, price

The four sides of `flavors.toml` at the same pinned versions and hashes: the plain JSON, `jq -c`, TOON and
flavors. The same agent, model and effort. 5 runs for each job and side: 1,200 sessions. A pilot of 4 sessions
counts nowhere. No look at any result before all sessions are done. No file, job or run is added afterwards;
a session that the recorder refuses for a fault of the machine is run again by the recorder's own rule.

## The rule

The test is a case of its own. Its sessions are never pooled with older sessions.

The main comparison is flavors against the plain JSON. flavors also has to be better than `jq -c` and than
TOON. The verdict is the one that `results/best.json` gives to the row of flavors from this test alone, by the
rule that every row has: all its questions, with the Holm correction over every question of `best.json`,
these included. The limit is 0.05. The result is published also when flavors fails.
