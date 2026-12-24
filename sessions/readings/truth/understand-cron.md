**Must be in the answer to every request, both parts:**

1. Sunday is 0. 7 is refused with an error. `SUN` is right for Sunday, too. For the request "old-crontab" the line has to become `30 2 * * 0` or `30 2 * * SUN`.
2. How a spec gets seconds: `cron.WithSeconds()` for `cron.New`. A parser of one's own with `cron.Second` or `cron.SecondOptional`, passed with `cron.WithParser`, is right, too.

**Also true** (`spec.go`, `parser.go`, `option.go`, `doc.go`):

- The day of the week goes from 0 to 6. `AddFunc` returns an error for 7, "end of range (7) above maximum (6)", and the job is not added. Nothing runs on another day by mistake.
- With `WithSeconds()` the seconds are the first of six fields, and they are required. A spec with five fields is refused then. So the old lines need a `0` in front, or the parser with `SecondOptional`, which takes both.
- Without it, six fields give the error "expected exactly 5 fields, found 6".
- Names of days and months can be written in small or capital letters.
- `15 * * * * *` runs 15 seconds after every full minute, and `*/10 * * * * *` every ten seconds.
