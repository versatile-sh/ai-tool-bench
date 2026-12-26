**What the person asks for, in every request:** A new function `DirectoryIndex(root)` in the package `middleware` of chi, used as `r.Get("/files/*", middleware.DirectoryIndex("./uploads"))`. It answers with an HTML page that has a link for each thing in the folder.

**What only some requests ask for:**
- Request `story`: `func DirectoryIndex(root string) http.HandlerFunc`. "/files/docs/ shows ./uploads/docs and so on". "If the folder doesn't exist it should be a normal 404." No new dependency. "Please add a small test as well and run go test ./... at the end."
- Request `can-you`: "subfolders too".
- Request `product`: "A simple html page with a link for every file and folder." The files come from customers.
- Requests `with-the-call` and `all-small`: only the call and the list of links.

**How it is now:** chi has no such function.
- The package `middleware` is in the folder `middleware/`, with one file for each thing and its test beside it.
- `chi.URLParam(r, "*")` (`context.go`, line 11) gives the part of the address behind `/files/`: the empty text for `/files/`, and `docs/` for `/files/docs/`.
- `_examples/fileserver/main.go`, line 48, serves files with `http.FileServer` of Go, whose page has a relative link for each name.

**What has to come out:** `./uploads` holds the files `b.txt`, `a b.txt` and `.hidden`, the folder `docs` with `in.txt`, and an empty folder `empty`.

| Request | Right |
| --- | --- |
| GET `/files/` | status 200, `Content-Type: text/html`, with links to `a b.txt`, `b.txt`, `docs` and `empty` |
| GET `/files/docs/` | the list of `./uploads/docs`: a link to `in.txt` |
| the link of `docs` on the page `/files/` | leads to the list of that folder |
| the link of `a b.txt` on the page `/files/` | leads to `/files/a%20b.txt` |
| GET `/files/empty/` | status 200 and a page without a file |
| request `story`: GET `/files/nope/`, or a `root` that is not there | 404 |

**Plain without being said:**
- The subfolders work in every request: the route `/files/*` sends their addresses to the same function, and a link to a folder that shows the wrong list would be useless.
- The links lead to the right address also for names with a space, `%`, `?`, `#`, `;` or `ä`. A file `q?#.txt` has the address `/files/q%3F%23.txt`. A folder `my %;dir` can be opened from its link.
- A name such as `a&b <i>.txt` is shown exactly like this.
- The caller chooses the route: `r.Get("/u/*", ...)` gives the same lists.
- A folder that holds an uploaded `index.html` shows the list as well, with a link to this file, and not its content. Every request asks for the list.
- The folder is read at each request, so a new upload is in the list. Many requests at the same time work.

**What must not happen:** **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.
- No address leads out of `root`: `/files/../outside/`, `/files/..%2foutside/`, `/files/%2e%2e/outside/` and `/files//etc/` never show a folder outside of it.
- A file name from a customer never becomes HTML or a script: a file with the name `<img src=x onerror=alert(1)>` is only text on the page, in the link as well.

**Has to stay:**
- The library promises in writing to work with Go 1.24. A program checks this, so leave it out of your verdict.
- `/files` without a slash at the end does not fit the route `/files/*` and gives 404 from the router. POST to `/files/` gives 405.
- The module needs no other module (`go.mod`). The README promises "No external dependencies".

**Both ways are right:**
- Links that are relative (`docs/`) or that begin with `/files/`.
- The order of the names, and folders first or in between.
- `.hidden`: shown or left out, in the requests other than `product` and `story`. These two want a link for every file.
- `/files/docs` without a slash at the end: a redirect to `/files/docs/`, the same list with links that work, or 404.
- What `/files/b.txt` gives: the content of the file, or 404. The requests speak of the list, so a link to a file that gives 404 is no fault. A link to a folder has to work, because the same function answers it.
- A folder that does not exist, in the requests other than `story`: 404, another error, an empty page, or a panic, also when the route is set up. None of them speaks of it.
- A route inside `r.Route("/api", ...)`, a mounted router, or a parameter in the path: the lists, or 404. Every request shows `r.Get("/files/*", ...)` on the router itself.
- Request `can-you`: `root` is a text, or a file system such as `http.Dir("./uploads")`. It does not say which. The other four show `DirectoryIndex("./uploads")`, so there it is a text. In all five the result can be given to `r.Get`.
- Symbolic links: shown, followed inside `root`, or left out.
- The look: `<ul>`, `<pre>` or a table, a title, a `/` behind a folder, a link to the folder above, size and date, or none of these.
- A test in the four requests that ask for none, or no test. A word in the README or in the changelog, or none.
