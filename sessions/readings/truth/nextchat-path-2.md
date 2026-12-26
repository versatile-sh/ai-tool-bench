**Must be in the answer to every request:** `chat` of `ChatGPTApi`, `collectModelsWithDefaultModel`, `collectModelTableWithDefaultModel`, `collectModelTable`, in this order.

1. `chat` in `client/platforms/openai.ts` calls `collectModelsWithDefaultModel` (line 285).
2. That calls `collectModelTableWithDefaultModel` (`utils/model.ts`, line 184).
3. That calls `collectModelTable` (line 143).

An answer that goes through `collectModels` is wrong for this question.
