**Must be in the answer to every request:** the edge `kg-e0-secondary`.

**Wrong, although it looks right:** `kg-e0-tertiary`, whose primary source is SemMedDB. `kg-e0-primary` has DrugBank. The word "primary" in that id says nothing about DGIdb.

**Also true** (the result):

- It goes from `CHEBI:31690` (imatinib) to `NCBIGene:25` (ABL1) with `biolink:affects`, direction `decreased`.
- Its supporting data source is `infores:ctd`.
- The result binds it, together with `kg-e0-primary`, in one analysis.
- `kg-unbound` has no source at all.
- No other edge names DGIdb.
