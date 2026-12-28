**Must be in the answer to every request:** `finalize` and the four SVG export functions.

1. `SVGRenderer.finalize` calls `write_glyph_defs` (`crates/typst-svg/src/lib.rs`, line 441).
2. `svg`, `svg_in_bundle`, `svg_in_html` and `svg_merged` call `finalize`.

An answer that names only one export function is wrong. An answer that names other functions called `finalize` is wrong.
