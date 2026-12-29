**Must be in the answer to every request, both parts:**

1. No file is lost. A name that is taken gets a number before its ending: the second one is `(2)`. For report.pdf, Report.PDF, report.pdf the names are `report.pdf`, `Report (2).PDF`, `report (3).pdf`.
2. Capitals make no difference when it looks whether a name is taken. So `report.pdf` and `Report.PDF` count as the same name. Each file keeps its own way of writing.

**Also true** (`web/js/app/zip.js`, `zipEntryNamer`; run with the pinned version):

- Two files in different folders do not get in each other's way.
- `.gitignore` becomes `.gitignore (2)`, and `a.tar.gz` becomes `a.tar (2).gz`.
- The number says nothing about who sent the file.
