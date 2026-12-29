**What the person asks for, in every request:** A caption with letters outside of ASCII has to stand in the middle under the graph, like an English one with the same number of letters.

**How it is now:** `PlotMany` in `asciigraph.go` takes `len(config.Caption)`, the number of bytes. `тест` has 8 bytes and 4 letters.

**What has to come out,** for 16 points, as spaces between the axis and the caption:

| Caption | Today | Right |
| --- | ---: | ---: |
| `test` | 6 | 6 |
| `café` | 5 | 6 |
| `θεός`, `тест` | 4 | 6 |
| `тесттест` | 0 | 4 |

**Has to stay:** captions in ASCII, colours, and a caption that is wider than the graph: it begins right under the axis.

**Both ways are right:** what happens with characters that are two columns wide or that join others; a test, or none.
