# tide

`tide` is a Go package that reads the tide table of a harbour and answers three questions:

- When is the next high or low water?
- How high is the water at a given time?
- When is the water high enough for my boat?

It uses only the standard library and needs Go 1.22 or newer.

**Don't use it for navigation.** The package only knows what's in the table. Wind and air pressure can move the water by more than half a metre, so check an official forecast before you go out.

## Usage

```sh
go get example.org/tide
```

You need a text file with the name of the harbour on the first line and one event on each line after that:

```text
Saltby
2026-03-05 04:12 H 3.84
2026-03-05 10:30 L 0.62
2026-03-05 16:36 H 3.70
```

Times are in UTC. Heights are in metres above chart datum.

```go
table, err := tide.Parse(file)
high, err := table.Next(tide.High, time.Now())
height, err := table.Height(time.Now())
spans, err := table.Above(2.1, from, from.Add(24*time.Hour))
```

A `Table` never changes after it's been parsed, so you can share it between goroutines.

## Errors

There are two, and you can check for both with `errors.Is`:

- `tide.ErrFormat`: a line in the file is wrong. The message has the line number.
- `tide.ErrRange`: you asked for a time that isn't in the table.

## How accurate is it?

`Height` draws a cosine curve between two events. We compared that with the gauge in Saltby for 30 days in March 2025. On average it was off by 0.08 metres, and at worst by 0.23 metres.

If your harbour has a double high water, the curve is wrong.

## If you want to help

Open an issue before you start on a big change. We usually answer in a week or less.

MIT licence.
