**Must be in the answer to every request:** the name of the package, `vdm-scan-grammar`. "Yes" without the name is not enough.

**Wrong, although it looks right:** that no package has a GPL license, or that another package has one, too.

**Also true** (`components` in the file):

- It is version 1.3.0, and its license is GPL-3.0-only. Its description is "Grammar and tokenizer for VdM scan files".
- Its addresses are on the host `gitlab.local`, not on a public one. Its `purl` is `pkg:npm/vdm-scan-grammar@1.3.0`.
- It is the only one of the 43 components with a GPL license. The others have MIT (32), ISC (8), Apache-2.0 (1) and BSD-2-Clause (1).
- The editor itself, `lhc-vdm-editor` 0.0.1, has Apache-2.0. It stands above the list, in `metadata`.
- The file does not say which package needs which one, so it does not show how this one came in.
- The original file has `ms` 2.0.0 with MIT in this place.
