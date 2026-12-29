# Which projects the repeat of the lighter start uses

Written on 2026-12-28, before any job of the repeat was written and before any session.

## Used before

A repository is used before when an address of it on GitHub stands in any file of this benchmark. Every
repository of an owner who has such a repository is used before, too.

## Search

GitHub repository search, on 2026-12-28, for Go and then for JavaScript, one query for each of the licences
mit, apache-2.0, bsd-2-clause, bsd-3-clause and isc, the first 200 results of each:

    language:<language> license:<licence> fork:false archived:false stars:1000..8000 pushed:>=2026-06-01 size:<=3000

The results of one language are joined and sorted by stars from most to fewest, then by name.

## Choice

Repositories are taken in that order, at the newest commit of the default branch, until there are 8 for each
language and at most one for each owner. A repository is skipped when:

- it is used before;
- it has no `go.mod` or `package.json` at its root;
- in Go, its `go.mod` requires another module, or it has no test, because a session downloads no module;
- in JavaScript, it needs packages to run, or its test command is neither `node --test` nor `node <file>`,
  because a session installs nothing for it.

`chosen.tsv` has the 16 that passed, `dropped.tsv` every repository that was skipped on the way, with the reason.

## Before a chosen project gets a job

Its own tests have to pass in the container of a session, without a network. One that fails drops out, with the
reason, and the next one in the order takes its place.

## What the tests of the projects changed

Added on 2026-12-28, after the tests of the projects had run, before any job was written and before any session.

- In Go, `asaskevich/govalidator`, `dave/jennifer` and `Shopify/go-lua` dropped out, and the next ones in the order took
  their places.
- In JavaScript only 10 repositories passed the rule, and the tests of 4 of them pass in the container. So there are 4 and
  not 8. The other 4 places went to the next Go projects in the same order. The test has 12 projects in Go and 4 in
  JavaScript.
- Six repositories dropped out in JavaScript: `jasondavies/d3-cloud`, `leeoniya/uFuzzy`, `primer/github-vscode-theme`,
  `boyang-hu/website-rebuild-skill`, `amclubs/am-cf-tunnel-sub` and `dotenvx/dotenv-expand`.

`chosen.tsv` and `dropped.tsv` show the choice after this step, with the reasons.
