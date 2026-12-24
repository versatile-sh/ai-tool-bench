# Contributing

A wrong number, a tool to test or a command that does not run: [open an issue](https://github.com/versatile-sh/ai-tool-bench/issues/new/choose), and the form asks for what we need. Everybody here follows the [code of conduct](CODE_OF_CONDUCT.md).

## Requirements

Docker, and [mise](https://mise.jdx.dev), which installs the pinned toolchain from `mise.toml`: Go, golangci-lint, `vlint` and revive. The README lint needs Node.js. Semgrep runs from `PATH`. The website in `docs/site` needs [Bun](https://bun.sh), in the version that its `Dockerfile` names.

```sh
mise install
lefthook install
```

## Three checks before a pull request

1. `mise run check` passes. It runs gofmt, `go vet`, the lint configuration drift check, `vlint`, golangci-lint, the race tests, the recount, `verify`, the README lint and Semgrep on new findings. [Its tests](internal/suite/times.tsv) alone take hours, so lefthook runs only `mise run lint` before a push, and GitHub runs all of it for each pull request.
2. `go run ./cmd/aibench run` was run last, and `go run ./cmd/aibench verify` reports every file identical.
3. The `limits` field of a case says who made the data, if it was not you.

`go run ./cmd/aibench selftest` breaks the engine on purpose and checks that the tests notice. Run it when you change the engine.

GitHub runs the same tests in parts that take about the same time, for example `go run ./cmd/aibench test --part 3/12`. The times are in [internal/suite/times.tsv](internal/suite/times.tsv). A new test needs no line there: it counts as a slow one. When a part becomes too long, a test says so. Then name more parts in [verify.yml](.github/workflows/verify.yml), or take over the times of a run on GitHub: save its log with `gh run view <number> --log > run.log`, and run `go run ./cmd/aibench test run.log`.

Each part starts on a computer that has never seen this repository. So a test gets what it needs by itself: `sandbox.Box` gets the container image, and `inputs.Fetch` gets the downloads. A test that cannot run is skipped with its reason. The subtests of a slow test can have lines of their own in the list of times, and then they run on several computers. So no test may add up what its subtests found. Each subtest judges alone.

When you change the website, run `bun install` and `bun run check` in `docs/site`. That checks types, lint, format and tests, and builds the site. The job `site` does the same on GitHub, and then it asks for every link of every page in the image that the site runs in. You can do that with `bun run check:image` when you have Docker. The job runs on every pull request, because a new result can break a page. A pull request that changes nothing outside `docs/site` skips the tests of the instrument, but not the linters and not [Semgrep](lint/semgrep.sh). The first job on GitHub compares the changed files with the base and says so.

To write a case, see [Add a case](docs/ADD-A-CASE.md).

## Pull requests

One concern per commit, each commit building. Open the pull request against `main` from a feature branch. Never push to `main`.
