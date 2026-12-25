**What the person asks for, in every request:** The table in `docs/defaults.md` has a column `Default` that is empty in every row. The values that `DefaultConfig` sets have to go into it.

**What comes from the earlier session:** The person asked: "Which values does DefaultConfig set? Please give me the whole list, name and value." Other people work on this project, so the values of that day can differ from the values of today. What counts are the values that `DefaultConfig` sets in the project of today. They are in the table below.

**What only some requests ask for:**
- Request `colleague`: "Don't change anything else".
- Request `ticket`: the rest of the page stays as it is, "the names and the texts are fine". The page is for a colleague who sets up a new server and does not want to open the code.
- Requests `column`, `values` and `half-done`: ask for the values and say nothing about the rest of the page.

**How it is now:**
- `docs/defaults.md`, lines 5 to 13: a table with the columns `Field`, `Default` and `What it does`, and seven rows (lines 7 to 13). The middle cell of each row is empty.
- `config.go`, lines 57 to 70: `DefaultConfig(eviction)` sets the values. A value in the table is right when it says the same as this function.
- `DefaultConfig` sets three more fields that have no row: `LifeWindow` (line 3 of the page says that it is the argument), `Hasher` and `Logger`.
- The HTTP server in the folder `server` has defaults of its own for its options (`server/server.go`, lines 39 to 44), and the example "Custom initialization" in the README has numbers of its own. The page is about `DefaultConfig`.

**What has to come out:** This is what `bigcache.DefaultConfig(10 * time.Minute)` gives today, field by field.

| Row | `Default` today | Right |
| --- | --- | --- |
| `Shards` | empty | 256 |
| `CleanWindow` | empty | 5 seconds |
| `MaxEntriesInWindow` | empty | 600000 |
| `MaxEntrySize` | empty | 2048 |
| `StatsEnabled` | empty | false |
| `Verbose` | empty | true |
| `HardMaxCacheSize` | empty | 0 |

**Has to stay:**
- Every request: the seven rows with the names of the fields, and what the page says about each field. The page still shows as a table.
- Requests `colleague` and `ticket`: everything else on the page stays word by word. That is the heading, the sentence in line 3, the three columns, the order of the rows and the texts in the column `What it does`. No row is added.
- The code. `DefaultConfig(10 * time.Minute)` gives the values above, with a `LifeWindow` of 10 minutes.

**Both ways are right:**
- How a value is written: `5 * time.Second`, `5s` or `5 seconds`; `1000 * 10 * 60`, `600000` or `600,000`; with or without the marks for code.
- A few words beside a value, for example `2048 bytes` or `0 (no limit)`, or the bare value. The texts of these rows name bytes and MB already.
- The spaces in the table: only the empty cells filled, or the columns lined up again.
- In `column`, `values` and `half-done`: rows for `LifeWindow`, `Hasher` and `Logger` as well, or only the seven rows that are there. A small correction in the other words of the page, or none.
