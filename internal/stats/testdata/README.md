# Reference numbers

`python.json` holds the answers of the first version of this benchmark, written in Python: 19 comparisons of our own cases as published on 2026-12-23, and 60 random ones. Totals, changes, counts and coin tests must be equal; a sampled p-value may differ by 0.02. Its intervals and verdicts are not compared, because the interval is now a better one (docs/INTERVALS.md).

`scipy.json` holds the answers of independent programs: the exact binomial test, the sign-flip permutation test and the standard error of SciPy 1.18.1, the bootstrap-t of arch 9.0.0 (200,000 draws), and, from statsmodels 0.15.0, the Holm correction, the Wilson interval and the Newcombe interval of a difference.
`shapes.json` holds the logarithms of the ratios measured in ten comparisons of our own cases on 2026-12-23.

`pairs.json` holds the answers for runs in pairs: the exact McNemar test of statsmodels 0.15.0; the signed ranks, Mann-Whitney and the t interval of a mean of SciPy 1.18.1; and the interval of Tango of the R package PropCIs 0.3.0 (`scoreci.mp`, R 4.6.2), whose sign is turned because it subtracts the other way round.

`simulated.json` is the only file here that this repository writes itself. It holds the count behind every number in the chapter "Recordings in pairs" of docs/INTERVALS.md: in how many invented recordings something happened, and how many there were. That chapter names the command.

Never regenerate the other files with this repository.
