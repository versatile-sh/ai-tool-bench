**Must be in the answer to every request:** every function outside the tests that calls `showImageModal` in `app/components/sd/sd.tsx`.

1. `download` in `app/components/exporter.tsx`, line 483.
2. `viewSvgInNewWindow` in `app/components/markdown.tsx`, line 52.
3. `Sd` in `app/components/sd/sd.tsx`, line 170.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.
