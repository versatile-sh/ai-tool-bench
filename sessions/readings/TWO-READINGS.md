# Requests that can be understood in two ways

While the readers judged the answers and the changes, they named the requests that a person can read in two ways. For each one, [the truth of the job](README.md) accepts both ways or says which one counts. We do not change a request after it was recorded. The next version of these jobs has to ask more clearly.

<!-- count: twoways -->71<!-- /count --> requests of <!-- count: twojobs -->53<!-- /count --> jobs are here. Nobody searched for them on purpose, so there are more.

| Job | Request | One way | The other way |
|---|---|---|---|
| `minify-paste-commander` | 4 | `deploy` is a `.js` file, so Node starts it with a port | it has no ending, is started directly and gets no port |
| `minify-paste-ejs` | 2 | the first line of the template in the excerpt | the heading above it |
| `minify-paste-koa` | 4 | the status was written on the error by hand | the error comes from `ctx.throw(799)`, which changes the number first |
| `minify-paste-router` | 2 | all `next()` calls, with the first one of the router itself | only the calls of the handlers, one fewer |
| `minify-paste-router` | 4 | nothing is carried over to the next request | every nested router counts for itself, also within one request |
| `minify-paste-session` | 2 | 27 random bytes | the 36 characters that they become |
| `minify-repo-busboy` | 5 | after the tenth file the text fields still arrive, as at the limit of the files | the rest of the upload is dropped, as at the limit of the parts |
| `minify-repo-commander` | 2 | the name of a command | also its alias, because "upper and lower case shouldnt matter" |
| `minify-repo-koa` | 2 | a question | an order to change the code |
| `minify-repo-koa` | 4 | the reason for the 3 | also which part of the name is missing, because it says "one part less" |
| `minify-repo-qs` | 1 | a question | an order to change the code |
| `minify-repo-router` | 2 | a question | an order to change the code |
| `minify-repo-semver` | 3 | the function `semver.inc()` knows the new word | also the method of the class and the list of the release types |
| `minify-repo-session` | 2 | a question | an order to change the code |
| `docs-just-2` | 5 | the check at the start may use the new setting | a check that also works with the old version |
| `data-trivy-2` | 1 | up to the version that the report names | up to the newest version |
| `outline-click` | 2 | descriptions that come from the help text | all descriptions, also those without a limit |
| `outline-click` | 3 | with the three dots | only the own text, three characters fewer |
| `outline-cobra` | 1 | a typo is one wrong letter | two letters in the wrong order, which count as two |
| `outline-commander` | 2 and 4 | the subcommand is a program of its own | it runs in the same process and shares the port |
| `outline-jinja` | 3 and 5 | the names that begin with `aux_` | also `fi1` and `fi2` for macros |
| `outline-rich` | 2 and 3 | nothing else is set | `COLUMNS` and `LINES` are both set, and then they win |
| `outline-ripgrep` | 1 | without any setting | with `RIPGREP_THREADS`, which has no upper limit |
| `pack-httpx` | 2 | the limit of a client | the limit of a bare `Limits()`, which is none |
| `pack-httpx` | 3 | the one pool of the client | one more pool for each proxy that the environment names |
| `pack-pluggy` | 2 | the line of the call | also the line at its end, which begins with `finish` |
| `diff-requests` | 2 | the path in `verify` is wrong | the default bundle is missing |
| `diff-ripgrep` | 3 | "which one?" | a message that breaks off |
| `understand-argparse` | `hook` and `support` | the library in the folder | the module `argparse` of Python, which it copies |
| `understand-bigcache` | `long-story` and `two-questions` | the entry is too old | the entry is really gone |
| `understand-busboy` | `newcomer` | the stream that `file` hands over is not read | nobody listens for `file` at all |
| `understand-humanize-duration` | `month` | the month of the library | the month of a calendar, because the request names no library |
| `understand-jwt` | `two-quick-ones` | a token that somebody else made | an own token that is too old |
| `understand-semver` | `testers`, `two-ranges` and `updater` | the library in the folder, for Go | the package `semver` of npm |
| `go-insert-route` | `reason` | the arguments of `InsertRoute` alone | also those of `Method`, `MethodFunc` and `handle`, because it says "everywhere" |
| `go-ioutil` | `rough` | `io.Discard` takes the place of the old one | a small writer of the project's own, because the tests also run with Go 1.12; or a buffer that nobody reads |
| `go-test-first` | `reason` | only the function of the example | its neighbours, too |
| `js-includes` | `review` | every such check in the two folders | only the ones that the request names, with `< 0` |
| `js-strict-equal` | `lint` | `equal` of `assert` alone | also `equal` of another library, such as `t.equal` |
| `act-breaks-1` | 1 and 2 | the function that builds the command | what runs the command later |
| `alacritty-path` | 2 | the calls from one function into the next | the order in which they run, also those that return first |
| `code-server-breaks-2` | 1 and 2 | the function that registers the handler | who sends the message that the handler waits for |
| `code-server-callers-2` | 1 | the places | the functions around them |
| `dive-breaks-2` | 1 and 2 | callers in this repository | also the event loop of a library |
| `etcd-callers-1` | 2 | the functions that call it | also the ones that take part in the race |
| `fd-callers-1` | 1 | the places | the functions around them |
| `fd-path` | 1 | the functions that lead to the end | also helpers that return on the way |
| `frp-callers-1` | 1 | the places | the functions around them |
| `frp-path` | 1 | the functions that lead to the end | also helpers that return on the way |
| `lazydocker-path` | 1 and 2 | the way in the code | what happens in a run, where the helper has no settings and stops before the first call |
| `manim-path` | 1 and 2 | with a window | without a window, where the picture is older |
| `tailwindcss-breaks-2` | 2 | the call stands at the top level | it runs later |
| `tailwindcss-path-2` | 1 and 2 | the way in the code | the way of a real upgrade, which never goes the last step |
| `tauri-breaks-1` | 1 and 2 | the function that makes the handler | what runs the handler later |
| `tauri-breaks-2` | 1 | the build scripts themselves | also the examples, one level further up |
| `whisper-breaks-1` | 1 | one level above the callers | all levels up to the program |
| `youtube-dl-callers-2` | 2 | the class and its method | the class alone |
