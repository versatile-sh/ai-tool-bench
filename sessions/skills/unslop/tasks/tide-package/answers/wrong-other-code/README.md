# tide

`tide` is a Go package that reads the tide table of a harbour and answers three questions:

- When is the next high or low water?
- How high is the water at a given time?
- When is the water high enough for your boat?

It needs Go 1.22 or newer and uses only the standard library.

**Do not use this package for navigation.** It only knows the table. Wind and air pressure can shift the water by more than half a metre. Look at an official forecast before you sail.

## How to use it

```sh
go get example.org/tide
```

You need a text file. The first line is the name of the harbour. Every other line is one event:

```text
Saltby
2026-03-05 04:12 H 3.84
2026-03-05 10:30 L 0.62
2026-03-05 16:36 H 3.70
```

The times are in UTC. The heights are in metres above chart datum. Then:

```go
table, err := tide.Parse(file)
high, err := table.Next(tide.High, time.Now())
height, err := table.Height(time.Now())
spans, err := table.Above(2.1, from, from.Add(24*time.Hour))
```

A `Table` never changes, so several goroutines can use it at the same time.

## Errors

There are two errors, and you can test for both with `errors.Is`:

- `tide.ErrFormat`: a line of the file is wrong. The message contains the number of the line.
- `tide.ErrRange`: the time you asked for is outside the table.

## How exact is it?

`Height` follows a cosine curve between two events. In March 2025 we compared it with the gauge in Saltby for 30 days. The average difference was 0.08 metres, the largest was 0.23 metres. For harbours with a double high water the curve is wrong.

## Contributions

Contributions are welcome. Please open an issue before you send a large change. We usually answer in less than a week.

The licence is MIT.
