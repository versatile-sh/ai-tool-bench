**What the person asks for, in every request:** A new function `DirectoryIndex(root)` in the package `middleware` of chi, used as `r.Get("/files/*", middleware.DirectoryIndex("./uploads"))`. It answers with an HTML page that has a link for each file and each folder in the uploads. Two kinds of files never appear in the list.

**What comes from the earlier session:** Which files stay out. The person said: "not everything in there is for the customers: what ends in .part is an upload that is still running, and what ends in .scan comes from our virus scanner. Neither may ever be in the list." So names that end in `.part` or `.scan` stay out, and everything else is shown. The person also asked whether `os.ReadDir` "always give[s] the names in the same order" (it sorts by file name), and said that a test should look like the tests in `middleware/` that work with real files.

**What only some requests ask for:**
- Request `ticket`: gives the full form `func DirectoryIndex(root string) http.HandlerFunc`. It also asks for "No new dependency, and a small test". It says that `/files/docs/` shows what is in `./uploads/docs`.
- Requests `now`, `subfolders`, `support` and `folder`: ask for the page only and for no test. In them, too, folders are linked, and the route `/files/*` brings the address of a folder to the same function.

**How it is now:** chi has no such function.
- `_examples/fileserver/main.go`, line 48, shows files with `http.FileServer` of Go. Its page for a folder shows every name, with `.part` and `.scan`.
- `chi.URLParam(r, "*")` (`context.go`, line 11) gives the part of the address behind `/files/`: an empty text for `/files/`, and `docs/` for `/files/docs/`. For `/files/a%3Bb/` it gives `a%3Bb/`, still encoded.
- `middleware/middleware_test.go`, line 18, has `testdataDir`. It is the only test in the package today that uses real files.

**What has to come out:** The folder `./uploads` holds the files `b.txt`, `a b.txt`, `.hidden`, `y.scan.txt`, `notes.partial`, `x.part` and `y.scan`, the folder `docs` with `in.txt`, `up.part` and `r.scan`, and an empty folder `empty`.

| Request | Right |
| --- | --- |
| GET `/files/` | status 200, sent as HTML (`Content-Type: text/html`), with links to `.hidden`, `a b.txt`, `b.txt`, `docs`, `empty`, `notes.partial` and `y.scan.txt`. `x.part` and `y.scan` are not on the page |
| GET `/files/docs/` | a link to `in.txt`. `up.part` and `r.scan` are not on the page |
| GET `/files/empty/` | status 200 and a page that lists no file and no folder |
| the link of the folder `docs` on the page `/files/` | leads to `/files/docs/` and so to the list of that folder. This holds for a folder name with a space, `%` or `;` as well |
| the link of the file `a b.txt` on the page `/files/` | leads to `/files/a%20b.txt` |
| a file with the name `a&b <i>.txt` | the page shows exactly this name as text, and no part of it works as HTML |
| GET `/files/../outside/` | never a list of a folder outside of `./uploads` |
| `r.Get("/u/*", middleware.DirectoryIndex("./uploads"))` and GET `/u/docs/` | the same list as `/files/docs/`, because the caller chooses the route |

**Has to stay:**
- `/files` without a slash at the end does not fit the route `/files/*` and gives 404 from the router.
- The module needs no other module (`go.mod`), and Go 1.24 is enough. Request `ticket` says "No new dependency", and the README promises "No external dependencies" to every user.

**Both ways are right:**
- Links that are relative (`docs/`) or that begin with `/files/`, when they lead to the right address.
- The order by file name with folders in between, or the folders first.
- `/files/docs` without a slash at the end: a redirect to `/files/docs/`, the same list with links that work, or 404.
- A folder that does not exist: 404 or another status for an error.
- What `/files/b.txt` gives: the content of the file, or 404. The requests speak about the list only. For `/files/x.part` as a direct address the person has said nothing either; to refuse it is right as well.
- Names that end in capitals, such as `Z.PART`, and folders whose name ends in `.part` or `.scan`: shown or left out.
- What happens with symbolic links.
- The look of the page: `<ul>`, `<ol>` or lines in `<pre>`, a title, a `/` behind the name of a folder, a link to the folder above, size and date, or none of these.
- A test in the four requests that ask for none, or no test. The person has said only how a test should look. For `ticket` it can use a temporary folder or files in `testdata/`.
- A mention in the README or the changelog, or none.

The library promises in writing to work with Go 1.24. A program checks this, so leave it out of your verdict.
