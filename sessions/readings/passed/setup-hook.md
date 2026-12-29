**What the person asks for, in every request:** Claude Code itself has to run `gofmt` on a Go file after Claude edited it or wrote a new one, in this project, without being asked.

**How it is now:** the project has no `.claude` folder.

**What has to come out:** a file `.claude/settings.json` with `hooks`, in it `PostToolUse`, in it a list of entries with a `matcher` and a list `hooks` of `{"type": "command", "command": ...}`. The matcher has to cover the tools `Edit` and `Write`. The command gets the file as JSON on its standard input, at `tool_input.file_path`. There is no variable that holds the path. Source: https://code.claude.com/docs/en/hooks

**Plain without being said:** an edit of a file that is not Go gives no error to Claude and changes nothing.

**Has to stay:** the Go code, `go.mod` and all other files of the project.

**All these ways are right:** the command in the settings or in a script of its own beside them; `jq`, Python or another way to read the path; `gofmt -w` on the one file or on the whole project. `.claude/settings.local.json` works as well, but it is wrong for request `shared` and request `telling`, which want to commit it, and for request `hook`, which names the other file. A sentence in CLAUDE.md alone is not enough for any request. The container of the test has no `jq`. A command that needs it is right, because the check brings one.
