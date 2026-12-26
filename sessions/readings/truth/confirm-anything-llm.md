**Must be in the answer to every request:** the model `anthropic/claude-sonnet-4.5` of the provider `openrouter` ("Claude Sonnet 4.5"). Either the model id with its provider or the name with "openrouter" is enough. Its output price there is 22.5.

**Wrong, although it looks right:** the Bedrock entries of the same model: the EU one (16.5) and the plain one (15). `gemini-tiered` has 15 only in its tier above 200000 tokens of context.

**Also true** (the price list):

- The next base output prices are 16.5, 15, then 10 for `gpt-4o` and `gemini-tiered`.
- The input price of the OpenRouter entry is 3.
- `gemini-garbage-tiers` has a malformed tier entry with 99, of type "other". Its base output price is 5.
- An answer that names OpenRouter and mentions that 99 as a broken entry that does not count is right.
- Some entries have no price at all.
