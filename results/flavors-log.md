# Our short log form on 24 logs of 24 server programs, as text

**The idea.** Write the same log in our short form and compare what a model would have to read.

**Question.** When a person pastes a log, how much shorter is our short form than the log, and what does it leave out?

## How this test is built

|  |  |
|---|---|
| **Test** | Log reading |
| **Jobs** | 24 logs of 24 public server programs, made in containers without a network |
| **Runs** | 3 per item and side; one different byte stops the case |
| **Agent** | none: the tool runs directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Those facts still visible, wherever they stand. A clock time with its part of a second, a path, a network address and a name=value pair each count as one fact more, and only in one piece. |
| **Who judges** | a program: it looks for each clock time, part of a second, word and number of three digits or more of the log in the shorter text, and for each clock time with its part of a second, path, network address and name=value pair in one piece |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The 24 logs of the test with Claude, unchanged, so this test is no new evidence about other logs. We made them ourselves and the program is ours. Checked: each different clock time, part of a second, word and longer number of the log, and each clock time with its part of a second, path, network address and name=value pair in one piece. We chose all of these after the form was made, and added the kinds in one piece after the first result was read. Without them 6,763 of 6,763 facts are there, with them 8,263 of 10,147. The rest is cut in the middle: 1,417 of 1,998 clock times, 387 of 1,013 name=value pairs, 66 of 244 paths and 14 of 129 network addresses. The form writes a time only as far as it is new, and a name for a repeated start can end inside a path, an address or a pair, so a reader has to put them together. Still open is a test on new logs, with the facts to look for fixed before it runs. The program itself makes the same bytes again in every call and leaves the log as it is when one differs. logzip is not in this test: its program cannot start in the box of this kind of test. Whether a model reads the form as well is in the test with pasted logs, not here. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 10,147 of 10,147 (100.0%) | 190,275 | the reference | 188,336 | the reference | 515,303 | the reference |
| log | information still visible: 8,263 of 10,147 (81.4%) | 128,597 | -34.1% (-41.1% to -28.3%) | 127,087 | -34.1% (-41.1% to -28.3%) | 367,525 | -30.6% (-38.2% to -24.5%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### log vs raw

**Thesis.** Our short form is shorter than the log and leaves nothing out.

**Verdict: shorter text in most examples, but information is missing.**

**Quality first**

- information still visible: 8,263 of 10,147 (81.4%), against 10,147 of 10,147 (100.0%); difference -18.6 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -34.1%; 95% interval: -41.1% to -28.3%
- better in 24 items, worse in 0, equal in 0; a fair coin would split 24 items at least this unevenly with probability < 0.0001
- same exit code as the original in 24 of 24
- tokens_cl100k: -34.1% (-41.1% to -28.3%), shorter text
- bytes: -30.6% (-38.2% to -24.5%), shorter text

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 24 of 24 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0001 in 10,000 random draws, which agrees
- count tokens with a second counter: improves

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -28.3%).

**What this test could have seen on tokens:** a real change of -16.8% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| log vs raw | information still visible | 10,147 of 10,147 (100.0%) | 8,263 of 10,147 (81.4%) | -18.6 points, everything counted | 0 / 1,884 / 8,263 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| log vs raw | tokens | 190,275 | 128,597 | -32.4% | -30.0% | -34.1% | -41.1% to -28.3% | 24 / 0 / 0 | < 0.0001 | 0 | shorter text |
| log vs raw | tokens_cl100k | 188,336 | 127,087 | -32.5% | -30.0% | -34.1% | -41.1% to -28.3% | 24 / 0 / 0 | < 0.0001 | 0 | shorter text |
| log vs raw | bytes | 515,303 | 367,525 | -28.7% | -26.3% | -30.6% | -38.2% to -24.5% | 24 / 0 / 0 | < 0.0001 | 0 | shorter text |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | log | raw: facts | log: facts |
|---|---|---|---|---|
| `activemq` | 1,744 | 1,334 | 176 of 176 | 152 of 176 |
| `alertmanager` | [6,129](evidence/flavors-log/alertmanager.raw.txt) | [3,498](evidence/flavors-log/alertmanager.log.txt) | 429 of 429 | 304 of 429 |
| `authelia` | [5,886](evidence/flavors-log/authelia.raw.txt) | [4,425](evidence/flavors-log/authelia.log.txt) | 186 of 186 | 186 of 186 |
| `caddy` | [11,835](evidence/flavors-log/caddy.raw.txt) | [8,794](evidence/flavors-log/caddy.log.txt) | 238 of 238 | 216 of 238 |
| `cassandra` | [10,666](evidence/flavors-log/cassandra.raw.txt) | [8,937](evidence/flavors-log/cassandra.log.txt) | 485 of 485 | 412 of 485 |
| `couchdb` | [7,558](evidence/flavors-log/couchdb.raw.txt) | [5,556](evidence/flavors-log/couchdb.log.txt) | 392 of 392 | 338 of 392 |
| `envoy` | [10,561](evidence/flavors-log/envoy.raw.txt) | [7,450](evidence/flavors-log/envoy.log.txt) | 627 of 627 | 584 of 627 |
| `etcd` | [10,937](evidence/flavors-log/etcd.raw.txt) | [7,607](evidence/flavors-log/etcd.log.txt) | 611 of 611 | 503 of 611 |
| `flink` | 8,689 | 5,291 | 557 of 557 | 452 of 557 |
| `fluentbit` | [12,822](evidence/flavors-log/fluentbit.raw.txt) | [5,929](evidence/flavors-log/fluentbit.log.txt) | 756 of 756 | 462 of 756 |
| `gitea` | [3,642](evidence/flavors-log/gitea.raw.txt) | [2,518](evidence/flavors-log/gitea.log.txt) | 300 of 300 | 293 of 300 |
| `gotify` | [2,570](evidence/flavors-log/gotify.raw.txt) | [1,819](evidence/flavors-log/gotify.log.txt) | 44 of 44 | 44 of 44 |
| `influxdb` | [10,488](evidence/flavors-log/influxdb.raw.txt) | [5,476](evidence/flavors-log/influxdb.log.txt) | 912 of 912 | 561 of 912 |
| `kafka` | [8,866](evidence/flavors-log/kafka.raw.txt) | [5,333](evidence/flavors-log/kafka.log.txt) | 405 of 405 | 302 of 405 |
| `nats` | [8,419](evidence/flavors-log/nats.raw.txt) | [4,916](evidence/flavors-log/nats.log.txt) | 480 of 480 | 339 of 480 |
| `postgres` | [9,958](evidence/flavors-log/postgres.raw.txt) | [7,190](evidence/flavors-log/postgres.log.txt) | 707 of 707 | 608 of 707 |
| `prometheus` | [3,887](evidence/flavors-log/prometheus.raw.txt) | [2,027](evidence/flavors-log/prometheus.log.txt) | 445 of 445 | 359 of 445 |
| `rabbitmq` | [12,499](evidence/flavors-log/rabbitmq.raw.txt) | [8,444](evidence/flavors-log/rabbitmq.log.txt) | 801 of 801 | 644 of 801 |
| `registry` | [8,862](evidence/flavors-log/registry.raw.txt) | [8,529](evidence/flavors-log/registry.log.txt) | 276 of 276 | 257 of 276 |
| `rqlite` | [1,238](evidence/flavors-log/rqlite.raw.txt) | [1,099](evidence/flavors-log/rqlite.log.txt) | 143 of 143 | 143 of 143 |
| `telegraf` | [3,187](evidence/flavors-log/telegraf.raw.txt) | [1,100](evidence/flavors-log/telegraf.log.txt) | 100 of 100 | 100 of 100 |
| `traefik` | [14,182](evidence/flavors-log/traefik.raw.txt) | [11,212](evidence/flavors-log/traefik.log.txt) | 170 of 170 | 170 of 170 |
| `valkey` | [8,091](evidence/flavors-log/valkey.raw.txt) | [5,932](evidence/flavors-log/valkey.log.txt) | 562 of 562 | 510 of 562 |
| `victoriametrics` | [7,559](evidence/flavors-log/victoriametrics.raw.txt) | [4,181](evidence/flavors-log/victoriametrics.log.txt) | 345 of 345 | 324 of 345 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published. Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run flavors-log` writes it to `.cache/withheld/flavors-log/` on your computer.

## Exact commands

| Item | raw | log |
|---|---|---|
| `activemq` | <code>cat /inputs/activemq_log/activemq_log</code> | <code>log &lt; /inputs/activemq_log/activemq_log</code> |
| `alertmanager` | <code>cat /inputs/alertmanager_log/alertmanager_log</code> | <code>log &lt; /inputs/alertmanager_log/alertmanager_log</code> |
| `authelia` | <code>cat /inputs/authelia_log/authelia_log</code> | <code>log &lt; /inputs/authelia_log/authelia_log</code> |
| `caddy` | <code>cat /inputs/caddy_log/caddy_log</code> | <code>log &lt; /inputs/caddy_log/caddy_log</code> |
| `cassandra` | <code>cat /inputs/cassandra_log/cassandra_log</code> | <code>log &lt; /inputs/cassandra_log/cassandra_log</code> |
| `couchdb` | <code>cat /inputs/couchdb_log/couchdb_log</code> | <code>log &lt; /inputs/couchdb_log/couchdb_log</code> |
| `envoy` | <code>cat /inputs/envoy_log/envoy_log</code> | <code>log &lt; /inputs/envoy_log/envoy_log</code> |
| `etcd` | <code>cat /inputs/etcd_log/etcd_log</code> | <code>log &lt; /inputs/etcd_log/etcd_log</code> |
| `flink` | <code>cat /inputs/flink_log/flink_log</code> | <code>log &lt; /inputs/flink_log/flink_log</code> |
| `fluentbit` | <code>cat /inputs/fluentbit_log/fluentbit_log</code> | <code>log &lt; /inputs/fluentbit_log/fluentbit_log</code> |
| `gitea` | <code>cat /inputs/gitea_log/gitea_log</code> | <code>log &lt; /inputs/gitea_log/gitea_log</code> |
| `gotify` | <code>cat /inputs/gotify_log/gotify_log</code> | <code>log &lt; /inputs/gotify_log/gotify_log</code> |
| `influxdb` | <code>cat /inputs/influxdb_log/influxdb_log</code> | <code>log &lt; /inputs/influxdb_log/influxdb_log</code> |
| `kafka` | <code>cat /inputs/kafka_log/kafka_log</code> | <code>log &lt; /inputs/kafka_log/kafka_log</code> |
| `nats` | <code>cat /inputs/nats_log/nats_log</code> | <code>log &lt; /inputs/nats_log/nats_log</code> |
| `postgres` | <code>cat /inputs/postgres_log/postgres_log</code> | <code>log &lt; /inputs/postgres_log/postgres_log</code> |
| `prometheus` | <code>cat /inputs/prometheus_log/prometheus_log</code> | <code>log &lt; /inputs/prometheus_log/prometheus_log</code> |
| `rabbitmq` | <code>cat /inputs/rabbitmq_log/rabbitmq_log</code> | <code>log &lt; /inputs/rabbitmq_log/rabbitmq_log</code> |
| `registry` | <code>cat /inputs/registry_log/registry_log</code> | <code>log &lt; /inputs/registry_log/registry_log</code> |
| `rqlite` | <code>cat /inputs/rqlite_log/rqlite_log</code> | <code>log &lt; /inputs/rqlite_log/rqlite_log</code> |
| `telegraf` | <code>cat /inputs/telegraf_log/telegraf_log</code> | <code>log &lt; /inputs/telegraf_log/telegraf_log</code> |
| `traefik` | <code>cat /inputs/traefik_log/traefik_log</code> | <code>log &lt; /inputs/traefik_log/traefik_log</code> |
| `valkey` | <code>cat /inputs/valkey_log/valkey_log</code> | <code>log &lt; /inputs/valkey_log/valkey_log</code> |
| `victoriametrics` | <code>cat /inputs/victoriametrics_log/victoriametrics_log</code> | <code>log &lt; /inputs/victoriametrics_log/victoriametrics_log</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| log | https://github.com/versatile-sh/setsuzoku/releases/download/v0.3.0/setsuzoku-log-linux-x86_64 | `ab140c74c2c51f83fbe3927ae3b44502b0c4db1db818a13917c82dbe9eaf8956` |
| activemq_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/activemq.log | `f33d41352f22882962f069f14be2cc3d13319d07f893e15bd939e5806f3cbfd6` |
| alertmanager_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/alertmanager.log | `8f743da1f06ece4740b70c97ebbc8248ee8fefbd94214d79f4d3020ab5417827` |
| authelia_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/authelia.log | `edcf6ac10820283eb50bd0b898f1ea35d6f9c498fd3634bf9e224d2a05cc61b2` |
| caddy_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/caddy.log | `36b3e26fc5d5f1ba9b43de7e025b2da90ca811ae913a85f75fc9d538a1a191bb` |
| cassandra_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/cassandra.log | `ea56a4256a14552d7f50f3fe54b55c29e7f655db368496933ba026c2b6279f5e` |
| couchdb_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/couchdb.log | `f7f725e26fe49f058037f3fc0a9c29f566e82dc8dfafd825486c5bb3919d4f6b` |
| envoy_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/envoy.log | `e0e86fa283eb1f14919e4f894c7dd17bebe52d544f1b9dfcca71e8b8cd530b75` |
| etcd_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/etcd.log | `508dd4be9ad386892cf3b3a25545777a1cf340f8c3187f489f3603b9b3127642` |
| flink_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/flink.log | `4886ccf6552454b93fc6e62456941cea89b2db3e711643eb9494166886c0a0e7` |
| fluentbit_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/fluentbit.log | `fc2808b830f8bfb8ad5a8aa5bfb83a8c077754be5d62f0bf67970e792da2da29` |
| gitea_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/gitea.log | `2db5f4c777139494895ad99ae4dcdba1821745ece6ef1508e64a50d509b09280` |
| gotify_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/gotify.log | `a69f16d51c02829b9dd22fbfb376255f26e36df82958d56f48ac707379626de8` |
| influxdb_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/influxdb.log | `4d11386cdbf277e8b28ac91c96a8c41336869f672bb50d72d7fd54bc5e93a29d` |
| kafka_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/kafka.log | `31720390433387906cd6723a1f82fe4ceed7ddee5c4895d80f1d4478c0ab0eb2` |
| nats_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/nats.log | `2c664ce41ff73c8076d649d975621994e9253d55c97e261a85bdabc1139ccfec` |
| postgres_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/postgres.log | `b034755766b84cc5cbfd9b613268aef6fcdddfffb234b3b4c5510d718a7643d9` |
| prometheus_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/prometheus.log | `ac31413e7cd81e11bbe2fd9c803853b42556bb602cbaba55988ed32ec83acf95` |
| rabbitmq_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/rabbitmq.log | `08af17992ff4b87c9632f5a070330cb4c15688f2c0ffdeeb62727ae883aa6c29` |
| registry_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/registry.log | `9c1cd87603df0bb5568ea6b0bd21d6935ee85eaafc953a721a518da18406d389` |
| rqlite_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/rqlite.log | `b078bdfae971bc1ea5227db13c9033ee2bef1612c8a37cbf9378cac78556265f` |
| telegraf_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/telegraf.log | `e52f232ba0ee5f31604ddfc086e5e4d3966770c62ea8e58df9352660b4cdc7a0` |
| traefik_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/traefik.log | `94414482fab4f0f5bf7c98e1aa630aa888d5c23bf292b25d27ee64d8577b600f` |
| valkey_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/valkey.log | `ce058cb8a552613dd3f009d67e0c9e28b4c16ebdb0438884057b382cc4e7f381` |
| victoriametrics_log | https://raw.githubusercontent.com/versatile-sh/ai-tool-bench/main/sessions/pasted-log/logs/victoriametrics.log | `4423ab0773eb6c1185ca6ad93131cf2e29a13a9fa85e24f1ef6c43f2b583547a` |
