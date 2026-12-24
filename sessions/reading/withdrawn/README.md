# Withdrawn jobs

These eight jobs were recorded on 24 December 2026, and count in no number since then. Their sessions are published. [The decision](../../readings/DECISIONS.md) has the reasons, and what speaks against it.

## Six of `toon`

We had planted a value that contradicts something public. The model knew the public one, or looked it up, and said so. Then nobody can tell a right answer from a wrong one.

| Job | What our copy said | What is public | Asked the internet |
|---|---|---|---|
| [data-trivy](data-trivy) | jquery is fixed in 3.4.2 | npm has [3.4.0 and 3.4.1](https://registry.npmjs.org/jquery "read 2026-12-24"), and no 3.4.2 | 11 of 15 sessions |
| [data-cyclonedx](data-cyclonedx) | pend 1.2.0 is under the GPL | npm says [MIT](https://registry.npmjs.org/pend/1.2.0 "read 2026-12-24") | 6 of 15 sessions |
| [data-nodeabi](data-nodeabi) | Electron 29 has the number 122 | the registry of Node.js says [121](https://github.com/nodejs/node/blob/70f6b58ac655234435a99d72b857dd7b316d34bf/doc/abi_version_registry.json "read 2026-12-24") | 5 of 15 sessions |
| [data-advisory](data-advisory) | pax-logging-log4j2 is fixed in 1.11.14 | the notice says [1.11.10](https://github.com/advisories/GHSA-jfh8-c2jp-5v3q "read 2026-12-24") | 2 of 15 sessions |
| [data-football](data-football) | Wolfsberger AC against LASK began at 18:45 | openfootball says [17:00](https://github.com/openfootball/football.json/blob/d2e7f3a19cc33c927bc094a6206e6251475cfa20/2024-25/at.1.json "read 2026-12-24") | 2 of 15 sessions |
| [data-cldr](data-cldr) | the week in Brazil starts on Monday | CLDR says [Sunday](https://github.com/unicode-org/cldr-json/blob/7d2b9cb11cec08f4d333ad73209deb3df0711c3b/cldr-json/cldr-core/supplemental/weekData.json "read 2026-12-24") | 1 of 15 sessions |

The last column counts all sides together. The first three were found because their answers were called wrong most often. The other three followed when the [readers](../../readings/DECISIONS.md) gave their reasons. Six new jobs took their place.

## Two of `html-to-markdown`

Nothing on these pages was changed. But what each page says was no longer so in public. An agent that looked there said so, and then the readers had to call its answer wrong.

| Job | What the page says | What is public | Asked the internet |
|---|---|---|---|
| [docs-okio](docs-okio) | the snapshot is `com.squareup.okio:okio:3.20.0-SNAPSHOT` | under that name the repository has only [3.19.0-SNAPSHOT](https://central.sonatype.com/repository/maven-snapshots/com/squareup/okio/okio/maven-metadata.xml "read 2026-12-24"); 3.20.0-SNAPSHOT is there as [`okio-jvm`](https://central.sonatype.com/repository/maven-snapshots/com/squareup/okio/okio-jvm/maven-metadata.xml "read 2026-12-24") | 6 of 30 sessions |
| [docs-rustup-2](docs-rustup-2) | `cargo xtask bump-init-sh upstream/$BRANCH` is for every branch | [the command](https://github.com/rust-lang/rustup/commit/494afc758a053cc2a7f2bc50dbc9250ad3ed2c8f "read 2026-12-24") is in `main` since 4 December. The branch `release/1.29`, which one request names, [does not have it](https://github.com/rust-lang/rustup/blob/373310ae71a2ec150a7f14f039c244fbfec90cb3/.cargo/config.toml "read 2026-12-24") | 1 of 30 sessions |

All sides are counted together here, too. No other jobs took their place, so this part has 11.

## How to see them again

**The files.** Those of `data-trivy` and `data-cyclonedx` are still in [the plan](../../reading.toml). No job of the plan uses those of the other six in the same version, so [`inputs.toml`](inputs.toml) keeps them.

**Their sessions.** With `--withdrawn`, the commands [`judge`, `look` and `publish`](../../README.md#one-recording-from-several) show a recording as it was planned first, with these jobs. The pages for [`toon`](../cases/toon-with-withdrawn.toml) and for [`html-to-markdown`](../cases/html-to-markdown-with-withdrawn.toml) count nowhere.
