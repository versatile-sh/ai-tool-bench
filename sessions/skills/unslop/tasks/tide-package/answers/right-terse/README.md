# tide

Give it a tide table, and it tells you

1. when the next high or low water is,
2. how much water there is at 3 pm, or whenever you ask,
3. from when to when there is enough water for your boat.

> **Please don't navigate with this.** All it has is a table. The wind and the air pressure are not in there, and they can make a difference of more than 50 cm. That's what official forecasts are for.

## Install

    go get example.org/tide

Any Go from 1.22 on will do. There are no dependencies.

## The file

```text
Saltby
2026-03-05 04:12 H 3.84
2026-03-05 10:30 L 0.62
2026-03-05 16:36 H 3.70
```

First line: the harbour. Below it, one line for each high (H) and low (L) water, with the time in UTC and the height in metres above chart datum.

## The code

```go
table, err := tide.Parse(file)
high, err := table.Next(tide.High, time.Now())
height, err := table.Height(time.Now())
spans, err := table.Above(2.1, from, from.Add(24*time.Hour))
```

You can use one table from many goroutines, since nothing in it ever changes.

If something goes wrong, check with `errors.Is`:

| Error | Meaning |
|---|---|
| `tide.ErrFormat` | There is a bad line in your file. The message says which. |
| `tide.ErrRange` | You asked for a time that is not in the table. |

## Can I trust the heights?

We put `Height` next to the gauge in Saltby for 30 days in March 2025. On average it was 8 cm off, and 23 cm on the worst day. It draws a cosine from one event to the next, and that's a fair picture of most harbours. It is not one if your harbour has a double high water.

## Want to change something?

Go ahead. For anything big, open an issue first, so that we can talk about it. Give us up to a week for a reply.

MIT licence.
