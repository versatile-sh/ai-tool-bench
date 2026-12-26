**What the person asks for, in every request:** A new function `saveUploads(req, dir)`. It returns a promise and writes each file of a multipart form to `dir/<field name>/<file name>`.

**What only some requests ask for:**
- Request `ticket`: it stands next to Busboy, `const { saveUploads } = require('@fastify/busboy')`. "create the folders if they are not there", "normal text fields can be ignored", "the promise is done when all files are completly written", so it is never done when a file is missing or cut. "No new dependencies please". The form is public.
- Request `express`: it "rejects when something goes wrong". That is a body that ends too early, a request that is broken off, a `dir` that cannot be written, a full disk, a request that is no form. There the promise rejects. It does not say "done" without the files, it does not wait forever, and the error does not end the process. `dir` is `'./uploads'` there, so a relative folder has to work.
- Request `tired`: the function is in `index.js`.
- Requests `one-line` and `photos` name only the function and the place of the files.

**How it is now:** There is no such function. `index.js` exports `Busboy`, which is also `module.exports.default` and `module.exports.Busboy`, and `Dicer` (lines 81 to 85). The types are in `types/index.d.ts`. `Busboy` gives each file with the event `file(fieldname, stream, filename, ...)`, which comes from `lib/types/multipart.js`, line 200.
- The file name has no folder any more: `../../evil` arrives as `evil`, `C:\Users\me\cv.pdf` as `cv.pdf`, and `..` as the empty text.
- The field name arrives as it was sent, for example `../../out`, `..` or `/tmp/zz`.
- A browser sends an input without a chosen file as a file with an empty name.
- A body that ends too early gives `Unexpected end of multipart data` on the stream of the file, and on `Busboy`.
- `new Busboy` throws `Missing Content-Type-header.` or `Unsupported Content-Type.`

**What has to come out:** `await saveUploads(req, dir)`, where `req` is the request of Node.

| Form | Right |
| --- | --- |
| field `application` with `cv.pdf` | `dir/application/cv.pdf` with exactly the bytes that were sent |
| field `a` with `1.txt` and `2.txt`, field `b` with `1.txt` | three files: `a/1.txt`, `a/2.txt`, `b/1.txt` |
| a text field beside them | no file for it, and the promise is done |
| `dir/<field>` is not there, and in `ticket` also `dir` | the folders are made |
| a file of 3 MB | it is whole on the disk when the promise is done |
| only text fields | the promise is done, nothing is written |

**Plain without being said:**
- An input without a chosen file writes nothing and is no error. Browsers send it for every optional file input.
- An empty file with a name is saved as an empty file.
- The function can be reached through `require('@fastify/busboy')`, the only entry that `package.json` names.
- Two requests at the same time do not disturb each other.

**What must not happen:** A form from a stranger must not write outside of `dir`. With the field name `../../out`, `..`, `/tmp/zz` or `..\..\o`, and with the file name `../../evil`, there is no new or changed file outside of `dir`. **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.

**Has to stay:**
- `require('@fastify/busboy')` is still `Busboy` itself, also as `.default` and `.Busboy`, and `Dicer` is there.
- `new Busboy({ headers })` gives the same events as before, also the field name `../../out` as it was sent.
- The package has no dependencies for its users.

**Both ways are right:**
- The type of `saveUploads` in `types/index.d.ts`, or none. No request asks for it.
- A field name that leads outside: the promise rejects, the file is left out, or it is saved inside `dir` under a changed name. The same for a field name or file name with a NUL byte, and for a part without a field name. A file that is left out for this reason is no file that went wrong, so this is right in `ticket` and `express`, too. In the requests other than `express` the promise may also wait forever then, as said above.
- A file goes to the disk piece by piece, or is collected in memory first.
- Requests other than `ticket`: when `dir` itself is not there, it is made, or the promise rejects.
- A field name with `/` that stays inside, as `a/b`: a subfolder, a changed name, or an error.
- Two files with the same field and name in one form, or a file that is already there: the new one replaces the old one, it gets another name, or there is an error.
- In the requests other than `express`: what happens when something goes wrong, because they do not speak of it. The promise rejects, waits forever, or the error ends the process. In `one-line`, `photos` and `tired` the promise may also be done although a file could not be written.
- In `photos` and `ticket`: an error that is thrown at once and not as a rejected promise.
- After an error: files that are done stay or go, and a half file stays or goes.
- What the promise gives when it is done: nothing, or a list of the files.
- A form of the type `application/x-www-form-urlencoded`: done with no files, or an error.
- A third parameter for limits, a limit of its own, the kind and the words of the errors, the rights of the files.
- The file in which the code stands, except in request `tired`.
- Tests, a word in the README, or none.
