# Reference counts

`tokens.jsonl.gz` holds one JSON object per line: a text and its number of tokens in `o200k_base` and `cl100k_base`, counted by OpenAI's own [tiktoken](https://github.com/openai/tiktoken) 0.12.0, which was told to read special markers as plain text.

The texts are random mixtures drawn with a fixed seed (every Unicode block, emoji, long runs of spaces and symbols, digits, control characters, terminal colours, special markers, contractions, code, logs), the first 592 characters of Unicode one by one, and texts of our own cases, as published in `results/evidence` when the file was made.

`lines.json` holds the number of lines and bytes of texts with every kind of line break, counted by the standard library of Python 3.12.

These numbers come from independent programs. Never regenerate them with this repository.
