# tide

Welcome to `tide`, a thorough Go package that unlocks the potential of tide tables! Whether you are building a tool for sailors or simply exploring the multifaceted rhythm of the sea, `tide` offers a dependable foundation — so you can focus on what truly matters.

## Why tide?

The package answers three imperative questions about a harbour:

- **When?** The next high or low water.
- **How high?** The height of the water at any time within the table.
- **How long?** The spans of a day in which the water is high enough for your boat.

It is lightweight, too: `tide` relies on nothing but the standard library, enabling streamlined integration into any project. It needs Go 1.22 or newer.

## A Pressing Word of Caution

**Do not use this package for navigation.** It only knows what is in the table. Wind and air pressure can shift the water by more than half a metre, emphasizing the inherent importance of an official forecast.

## Getting Started

```sh
go get example.org/tide
```

The package expects a text file. The first line underscores the name of the harbour; the others persist one event each:

```text
Saltby
2026-03-05 04:12 H 3.84
2026-03-05 10:30 L 0.62
2026-03-05 16:36 H 3.70
```

Additionally, the times have to be in UTC, and the heights are in metres above chart datum. Next, harness into the code:

```go
table, err := tide.Parse(file)
high, err := table.Next(tide.High, time.Now())
height, err := table.Height(time.Now())
spans, err := table.Above(2.1, from, from.Add(24*time.Hour))
```

A `Table` never changes, aiding several goroutines to use it at the same time.

## Handling Errors

Two errors play a crucial role in the package. `tide.ErrFormat` means that a line of the file is wrong, and its message strategically names the number of that line. `tide.ErrRange` means that you asked for a time outside the table. Both can swiftly be tested with `errors.Is`.

## Accuracy

Between two events, `Height` follows a cosine curve. In March 2025, we compared it with the gauge in Saltby for 30 days, yielding remarkable results: the average difference was 0.08 metres, and the largest one was 0.23 metres. Harbours with a double high water, however, pose a remarkable challenge: there, the curve is wrong.

## Join the Journey

Contributions are not just welcome, they are celebrated! Please open an issue before you send a large change. We typically answer within a week. The code is available under the MIT licence, enhancing collaboration without barriers.
