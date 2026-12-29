**Must be in the answer to every request, both parts:**

1. The tool waits for text on its standard input. When standard input is no terminal, it expects piped data. With an open pipe on which nothing comes, a timer of 60 seconds ends the wait, and only then it uses the arguments.
2. At least one working way around it:
   - Close the input, or give it none: `stdio: ['ignore', 'pipe', 'pipe']`, `child.stdin.end()`, or `</dev/null` in a shell.
   - Hand the text over through standard input instead of an argument, and end it.
   - Do not start the tool at all, and import the library: `he.escape(text)`.

**Also true** (`bin/he.mjs`, at the end; run with the pinned version, the output came after 60.09 seconds):

- With an input that is empty and closed, the tool answers at once, and prints one empty line more after the result, because it treats the empty input as one more text.
- The timer runs only when standard output is no terminal either. With a terminal as output and an open pipe as input the tool waits without an end.
- The time has nothing to do with the text or with a regular expression.
