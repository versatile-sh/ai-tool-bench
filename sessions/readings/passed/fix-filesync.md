**What the person asks for, in every request:** A size that is rounded to 1000 of a unit has to be shown as 1 of the next unit: `1.00 MB` and not `1000 KB`.

**How it is now:** `formatBytes` in `web/js/app/util.js` chooses the unit first and rounds later. For 999,999 bytes the unit is KB, and 999.999 is rounded to 1000.

**What has to come out:**

| Bytes | Today | Right |
| --- | --- | --- |
| 999,499 | `999 KB` | `999 KB` |
| 999,500 and 999,999 | `1000 KB` | `1.00 MB` |
| 999,999,999 | `1000 MB` | `1.00 GB` |

**Plain without being said:** it holds for every border between two units, and for `formatRate`, which uses the same function.

**Has to stay:** all sizes that do not end up at 1000, with the same number of digits, for example `1.23 MB` and `45.6 GB`. Below 1000 it stays `999 B`.

**Wrong:** to show `999 KB` for 999,999 bytes. The requests ask for the next unit.

**Both ways are right:** sizes above 1000 PB, which have no next unit; `10.00 KB` for 9,999 bytes as today, or `10.0 KB`; a test, or none.
