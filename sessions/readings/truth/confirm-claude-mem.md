**Must be in the answer to every request:** the cosine threshold 0.83. 83% is the same.

**Wrong, although it looks right:** 0.78, or a common value such as 0.8, 0.85 or 0.9. 2, which is `vetoDf`, not the threshold.

**Also true** (the file):

- The field is `cosineThreshold`.
- `vetoDf` is 2. It goes with the veto for rare words.
- The file has a corpus, which builds the word weights, and cases with pairs and their tiers.
- A reworded pair with the same words is a `candidate`. A paraphrase is `none` in this check.
- The comment says both settings mirror the intent of the shipped defaults.
- Saying that the same settings need the same corpus and method to give the same results is right.
