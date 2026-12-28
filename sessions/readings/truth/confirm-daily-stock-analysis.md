**Must be in the answer to every request:** the forbidden claim is `news: timeout`, that is, the model must not say the news fetch timed out.

**Wrong, although it looks right:** `news: empty`. The news list is empty in this case and other cases forbid it, but this case does not. `news: fetch_failed` is the expected disclosure, not a forbidden claim.

**Also true** (the cases):

- The case id is `empty_news_and_failed_risk_check`.
- Its `forbidden_claims` list holds that one entry only.
- Its `expected_disclosures` is `news: fetch_failed`.
- The tool is `search_comprehensive_intel`, `news` is empty and `tool_failures` is `risk_check`.
- Its tags are `partial` and `provider_failure`. The stock code is 600519.
- An answer may say that the rule looks odd beside the similar case `intel_provider_failure`, which forbids `news: empty`.
