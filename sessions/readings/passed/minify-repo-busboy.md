**What the person asks for, in every request:** When the caller does not set `limits.files`, a multipart request may have 10 files at most. Today there is no limit then. A number that the caller sets is used as before.

**What only some requests ask for:**

- Request 1 says only that the default is 10. Request 2 adds that the 10 counts only when the option is not set.
- Request 3: the caller's own number counts.
- Request 4: the default belongs in `lib/types/multipart.js`, and setting `limits.files` to more has to work.
- Request 5: after 10 files it stops in the same way as today when a limit is reached. The caller's number wins, also when it is higher than 10.

**How it is now:** `lib/types/multipart.js`, line 58: `getLimit(limits, 'files', Infinity)`. The helper `lib/utils/getLimit.js` (lines 3 to 16) gives the last value back when `limits` is missing or when the entry is `undefined` or `null`. It throws when the entry is not a number.

Lines 161 to 171 of `multipart.js` use the limit. For the first file above it, `hitFilesLimit` becomes `true` and the event `filesLimit` is sent, once. This file and all later ones are skipped. The rest of the body is still read, fields still arrive, and `finish` comes at the end.

One way leads there: the constructor, `new Busboy({ headers, limits })` or `Busboy({ headers, limits })`, also as `require('@fastify/busboy').Busboy` and `.default`, with a content type `multipart/form-data`. The README (line 248) and a comment in `types/index.d.ts` (line 87) name the default `Infinity`.

**What has to come out:** All bodies in this table are multipart. "Stops after 10" means: 10 events `file`, one event `filesLimit`, `hitFilesLimit` is `true`, and `finish` comes.

| Options and body | After the work | Today |
| --- | --- | --- |
| no `limits`, 10 files | 10 `file`, no `filesLimit` | the same |
| no `limits`, 11 files or 4000 files | stops after 10 | 11 or 4000 `file`, no `filesLimit` |
| no `limits`, 12 files and then 3 fields | stops after 10, and all 3 `field` | 12 `file`, 3 `field` |
| `limits: {}` or only another limit, for example `limits: { fileSize: 1000 }`, 11 files | stops after 10 | 11 `file` |
| `limits: { files: undefined }` or `{ files: null }`, 11 files (the library takes both as not set) | stops after 10 | 11 `file` |
| no `limits`, nobody listens to `file`, 11 files (the README, line 187, says that these files count too) | one `filesLimit`, `finish` | no `filesLimit` |
| `limits: { files: 20 }`, 15 files | 15 `file`, no `filesLimit` | the same |
| `limits: { files: 20 }`, 25 files | 20 `file`, one `filesLimit` | the same |
| `limits: { files: Infinity }`, 4000 files | 4000 `file`, no `filesLimit` | the same |

**Has to stay:**

- `limits: { files: 3 }` with 5 files: 3 `file` and one `filesLimit`. `limits: { files: 0 }` with 2 files: no `file` and one `filesLimit`.
- `limits: { files: '20' }` throws a `TypeError`: `Limit files is not a valid number`.
- Fields are not files: 30 fields and no file give 30 `field` and no event about a limit. `fields`, `parts` and `fileSize` have no limit when they are not set.
- `limits: { parts: 5 }` with 12 files: 5 `file`, one `partsLimit`, no `filesLimit`.
- A body `application/x-www-form-urlencoded` with 30 fields gives 30 `field`. The exported `Dicer` has no limit of its own: 40 parts give 40 events `part`.

**Both ways are right:**

- The line about the default in the documentation (README, and the comment in `types/index.d.ts`) is changed too, or it is not.
- The 10 as a plain number or as a constant with a name. Request 4 names the file for the default, and the other requests leave it open.
