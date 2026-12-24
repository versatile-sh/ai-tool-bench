# Reference numbers

`python.json` holds the answers of the first version of this benchmark, written in Python: 19 comparisons of our own cases as published on 2026-12-23, and 60 random ones. Totals, changes, counts and coin tests must be equal; a sampled p-value may differ by 0.02. Its intervals and verdicts are not compared, because the interval is now a better one (docs/INTERVALS.md).

`scipy.json` holds the answers of independent programs: the exact binomial test, the sign-flip permutation test and the standard error of SciPy 1.18.1, the bootstrap-t of arch 9.0.0 (200,000 draws), and, from statsmodels 0.15.0, the Holm correction, the Wilson interval and the Newcombe interval of a difference.
`shapes.json` holds the logarithms of the ratios measured in ten comparisons of our own cases on 2026-12-23.

Never regenerate these files with this repository.
