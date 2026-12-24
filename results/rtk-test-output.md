# rtk 1.4.0 on failing pytest runs

**The idea.** Let failing test runs print real reports, plainly and through the tool, and check that a person could still repair every test.

**Question.** When tests fail, how much smaller is the report, and does it still say what a person needs to repair them: which test, where, what went wrong and what the test printed?

## How this test is built

|  |  |
|---|---|
| **Test** | Command output |
| **Jobs** | 39 failing pytest runs in 10 forms, from a short traceback to one line per failure. They are all the pytest reports in rtk's folder tests/fixtures: every one ends with a failed test or an error, and none is left out |
| **Runs** | 2 per report and side, on two copies of the same files created in opposite orders; one different byte stops the case |
| **Agent** | none: the commands run directly, so no model can blur the result |
| **Model** | none |
| **What counts as quality** | Those facts still visible, and the same exit code. Whether a person or an agent then repairs the test is not measured here. |
| **Who judges** | a program: it takes four kinds of fact from the full report and looks for each one in the shorter report. test: the name of each failing test. place: the file and line of each step inside the project. error: the exception, the assertion, its message and the values that differ. output: what the failing test printed or logged. Warnings, timings and the fixed phrases of pytest do not count |
| **What keeps the sides apart** | one pinned container image, a new container for each run, no network, read-only inputs, an empty home folder and no setting of the computer that runs it |
| **Who measured** | this benchmark; you can run it yourself |
| **Measured without an interest in the result** | yes: measured by this benchmark |
| **Kind of evidence** | Executed, [what that means](../docs/METHOD.md#two-kinds-of-evidence) |
| **Limits** | The reports are saved ones from rtk's own test suite, so the vendor chose them and wrote its filter with them in hand. They are short: half have 612 characters or fewer, and the longest has 11,458. Long reports of real projects may give another result. A stand-in called pytest prints the saved report instead of running tests, so a flag that rtk adds cannot change the report; rtk adds --tb=short and -q when the agent gives neither, which happens in one of the 39 commands. rtk says how many error lines it leaves out. It does not say that it also leaves out what a test printed and the places in a Python traceback; to reports of 500 bytes or more it adds the command that prints the full report. That second read is not counted. There is no control with the flags of an expert, because a saved report cannot be printed again with other flags. Other test runners, for which rtk has filters too, are not measured here. Version tested: rtk 1.4.0, the newest release on 23 December 2026. |

## Scoreboard

| Side | Quality | tokens | tokens, typical change | tokens_cl100k | tokens_cl100k, typical change | bytes | bytes, typical change |
|---|---|---|---|---|---|---|---|
| raw (the reference) | information still visible: 230 of 230 (100.0%) | 11,062 | the reference | 11,006 | the reference | 46,666 | the reference |
| rtk | information still visible: 197 of 230 (85.7%) | 4,630 | -49.3% (-86.1% to -24.9%) | 4,600 | -49.3% (-85.8% to -24.5%) | 14,396 | -64.1% (-90.1% to -48.0%) |

Quality comes first: a smaller number is only good when the job is still done. Each number is a total over the items that every side has, and each change is against the reference, raw. Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.

## How to read the numbers

- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of 10 points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller.
- **95% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than 6 independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.

## Verdicts and their proof

### rtk vs raw

**Thesis.** rtk makes failing test reports smaller and keeps what a person needs to repair each test.

**Verdict: shorter output in most examples, but information is missing.**

**Quality first**

- information still visible: 197 of 230 (85.7%), against 230 of 230 (100.0%); difference -14.3 points, everything counted: worse

**Evidence for the thesis**

- tokens: typically -49.3%; 95% interval: -86.1% to -24.9%
- better in 9 items, worse in 1, equal in 0; a fair coin would split 10 items at least this unevenly with probability 0.0215
- same exit code as the original in 39 of 39
- tokens_cl100k: -49.3% (-85.8% to -24.5%), shorter output
- bytes: -64.1% (-90.1% to -48.0%), shorter output

**Evidence against it, or that weakens it**

- quality, information still visible: worse

**Attempts to overturn the answer on tokens: solid**

- remove any single item: same verdict in 10 of 10 attempts
- change the random seed: same verdict in 5 of 5 attempts
- use a second test, which turns the direction of each change at random: a result at least this strong appears with probability 0.0039 over every combination, which agrees
- count tokens with a second counter: improves
- ask all 1 questions of this test at once: the coin test becomes 0.0215

**What would change the answer on tokens:** an interval that reaches 0% (it now ends at -24.9%).

**What this test could have seen on tokens:** a real change of -68.1% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so "not proven" does not say that there is none. The number holds for a test that asks one question.

## Quality in numbers

| Comparison | What was checked | Right before | Right after | Difference | Better / worse / equal | Coin test | Verdict |
|---|---|---|---|---|---|---|---|
| rtk vs raw | information still visible | 230 of 230 (100.0%) | 197 of 230 (85.7%) | -14.3 points, everything counted | 0 / 33 / 197 | everything counted | **worse** |

Before is the side named second in the comparison, after is the side named first. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck.

## Comparisons

| Comparison | Measure | Total before | Total after | Total change | Median change | Typical change | 95% interval | Items better / worse / equal | Coin test | Items left out | This number alone |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 11,062 | 4,630 | -58.1% | -33.9% | -49.3% | -86.1% to -24.9% | 9 / 1 / 0 | 0.0215 | 0 | shorter output |
| rtk vs raw | tokens_cl100k | 11,006 | 4,600 | -58.2% | -33.4% | -49.3% | -85.8% to -24.5% | 9 / 1 / 0 | 0.0215 | 0 | shorter output |
| rtk vs raw | bytes | 46,666 | 14,396 | -69.2% | -56.1% | -64.1% | -90.1% to -48.0% | 10 / 0 / 0 | 0.0020 | 0 | shorter output |

Before is the side named second in the comparison, after is the side named first. The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck. The last column judges this one number and says nothing about quality.

## Every item: tokens

| Item | raw | rtk | raw: facts | rtk: facts |
|---|---|---|---|---|
| `make_test` | [1,671](evidence/rtk-test-output/make_test.raw.txt) | [685](evidence/rtk-test-output/make_test.rtk.txt) | 9 of 9 | 9 of 9 |
| `captured_dict_diff` | [167](evidence/rtk-test-output/captured_dict_diff.raw.txt) | [141](evidence/rtk-test-output/captured_dict_diff.rtk.txt) | 6 of 6 | 4 of 6 |
| `captured_e_line` | [86](evidence/rtk-test-output/captured_e_line.raw.txt) | [79](evidence/rtk-test-output/captured_e_line.rtk.txt) | 5 of 5 | 4 of 5 |
| `captured_underscore_lines` | [184](evidence/rtk-test-output/captured_underscore_lines.raw.txt) | [158](evidence/rtk-test-output/captured_underscore_lines.rtk.txt) | 14 of 14 | 9 of 14 |
| `collection_import_error` | [146](evidence/rtk-test-output/collection_import_error.raw.txt) | [95](evidence/rtk-test-output/collection_import_error.rtk.txt) | 3 of 3 | 3 of 3 |
| `collection_syntax_error` | [372](evidence/rtk-test-output/collection_syntax_error.raw.txt) | [104](evidence/rtk-test-output/collection_syntax_error.rtk.txt) | 4 of 4 | 4 of 4 |
| `config_warning` | [183](evidence/rtk-test-output/config_warning.raw.txt) | [86](evidence/rtk-test-output/config_warning.rtk.txt) | 4 of 4 | 4 of 4 |
| `conftest_setup_error` | [105](evidence/rtk-test-output/conftest_setup_error.raw.txt) | [84](evidence/rtk-test-output/conftest_setup_error.rtk.txt) | 6 of 6 | 6 of 6 |
| `deep_assertion` | [171](evidence/rtk-test-output/deep_assertion.raw.txt) | [130](evidence/rtk-test-output/deep_assertion.rtk.txt) | 8 of 8 | 5 of 8 |
| `dict_diff` | [143](evidence/rtk-test-output/dict_diff.raw.txt) | [140](evidence/rtk-test-output/dict_diff.rtk.txt) | 4 of 4 | 4 of 4 |
| `dir_with_spaces` | [117](evidence/rtk-test-output/dir_with_spaces.raw.txt) | [102](evidence/rtk-test-output/dir_with_spaces.rtk.txt) | 5 of 5 | 5 of 5 |
| `durations` | [110](evidence/rtk-test-output/durations.raw.txt) | [76](evidence/rtk-test-output/durations.rtk.txt) | 4 of 4 | 4 of 4 |
| `failure_with_warning` | [195](evidence/rtk-test-output/failure_with_warning.raw.txt) | [126](evidence/rtk-test-output/failure_with_warning.rtk.txt) | 5 of 5 | 5 of 5 |
| `helper_module_lint` | [86](evidence/rtk-test-output/helper_module_lint.raw.txt) | [69](evidence/rtk-test-output/helper_module_lint.rtk.txt) | 4 of 4 | 4 of 4 |
| `helper_module_raise` | [114](evidence/rtk-test-output/helper_module_raise.raw.txt) | [114](evidence/rtk-test-output/helper_module_raise.rtk.txt) | 7 of 7 | 7 of 7 |
| `lint_location` | [106](evidence/rtk-test-output/lint_location.raw.txt) | [110](evidence/rtk-test-output/lint_location.rtk.txt) | 4 of 4 | 4 of 4 |
| `long_param_id` | [234](evidence/rtk-test-output/long_param_id.raw.txt) | [198](evidence/rtk-test-output/long_param_id.rtk.txt) | 10 of 10 | 10 of 10 |
| `missing_fixture` | [158](evidence/rtk-test-output/missing_fixture.raw.txt) | [106](evidence/rtk-test-output/missing_fixture.rtk.txt) | 3 of 3 | 3 of 3 |
| `rst_heading_diff` | [107](evidence/rtk-test-output/rst_heading_diff.raw.txt) | [88](evidence/rtk-test-output/rst_heading_diff.rtk.txt) | 5 of 5 | 4 of 5 |
| `single_e_raise` | [51](evidence/rtk-test-output/single_e_raise.raw.txt) | [53](evidence/rtk-test-output/single_e_raise.rtk.txt) | 3 of 3 | 3 of 3 |
| `source_line_with_location` | [111](evidence/rtk-test-output/source_line_with_location.raw.txt) | [92](evidence/rtk-test-output/source_line_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_line_setup_error` | [127](evidence/rtk-test-output/tb_line_setup_error.raw.txt) | [105](evidence/rtk-test-output/tb_line_setup_error.rtk.txt) | 9 of 9 | 5 of 9 |
| `tb_line_two_locations` | [124](evidence/rtk-test-output/tb_line_two_locations.raw.txt) | [97](evidence/rtk-test-output/tb_line_two_locations.rtk.txt) | 5 of 5 | 3 of 5 |
| `tb_long_helper_module` | [152](evidence/rtk-test-output/tb_long_helper_module.raw.txt) | [71](evidence/rtk-test-output/tb_long_helper_module.rtk.txt) | 4 of 4 | 4 of 4 |
| `tb_long_indented_e_source` | [125](evidence/rtk-test-output/tb_long_indented_e_source.raw.txt) | [111](evidence/rtk-test-output/tb_long_indented_e_source.rtk.txt) | 6 of 6 | 5 of 6 |
| `tb_long_locals_frame_repr` | [183](evidence/rtk-test-output/tb_long_locals_frame_repr.raw.txt) | [75](evidence/rtk-test-output/tb_long_locals_frame_repr.rtk.txt) | 6 of 6 | 5 of 6 |
| `tb_long_locals_named_e` | [145](evidence/rtk-test-output/tb_long_locals_named_e.raw.txt) | [115](evidence/rtk-test-output/tb_long_locals_named_e.rtk.txt) | 5 of 5 | 5 of 5 |
| `tb_long_locals` | [151](evidence/rtk-test-output/tb_long_locals.raw.txt) | [71](evidence/rtk-test-output/tb_long_locals.rtk.txt) | 4 of 4 | 3 of 4 |
| `tb_long_locals_with_location` | [181](evidence/rtk-test-output/tb_long_locals_with_location.raw.txt) | [83](evidence/rtk-test-output/tb_long_locals_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_long` | [165](evidence/rtk-test-output/tb_long.raw.txt) | [151](evidence/rtk-test-output/tb_long.rtk.txt) | 8 of 8 | 8 of 8 |
| `tb_long_source_comment` | [167](evidence/rtk-test-output/tb_long_source_comment.raw.txt) | [83](evidence/rtk-test-output/tb_long_source_comment.rtk.txt) | 7 of 7 | 6 of 7 |
| `tb_long_source_line_with_location` | [159](evidence/rtk-test-output/tb_long_source_line_with_location.raw.txt) | [87](evidence/rtk-test-output/tb_long_source_line_with_location.rtk.txt) | 6 of 6 | 6 of 6 |
| `tb_native_captured_log` | [970](evidence/rtk-test-output/tb_native_captured_log.raw.txt) | [68](evidence/rtk-test-output/tb_native_captured_log.rtk.txt) | 5 of 5 | 3 of 5 |
| `tb_native` | [3,096](evidence/rtk-test-output/tb_native.raw.txt) | [139](evidence/rtk-test-output/tb_native.rtk.txt) | 12 of 12 | 7 of 12 |
| `tb_no` | [103](evidence/rtk-test-output/tb_no.raw.txt) | [109](evidence/rtk-test-output/tb_no.rtk.txt) | 4 of 4 | 4 of 4 |
| `tb_short_source_comment` | [108](evidence/rtk-test-output/tb_short_source_comment.raw.txt) | [86](evidence/rtk-test-output/tb_short_source_comment.rtk.txt) | 7 of 7 | 6 of 7 |
| `test_named_collecting` | [98](evidence/rtk-test-output/test_named_collecting.raw.txt) | [79](evidence/rtk-test-output/test_named_collecting.rtk.txt) | 6 of 6 | 6 of 6 |
| `two_captured_sections` | [113](evidence/rtk-test-output/two_captured_sections.raw.txt) | [73](evidence/rtk-test-output/two_captured_sections.rtk.txt) | 7 of 7 | 4 of 7 |
| `uv_run` | [278](evidence/rtk-test-output/uv_run.raw.txt) | [191](evidence/rtk-test-output/uv_run.rtk.txt) | 4 of 4 | 4 of 4 |

Each number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.

## Exact commands

| Item | raw | rtk |
|---|---|---|
| `make_test` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/make_pytest_fail_stdout_raw.txt &amp;&amp; make test</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/make_pytest_fail_stdout_raw.txt &amp;&amp; rtk make test</code> |
| `captured_dict_diff` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_dict_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_dict_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `captured_e_line` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_e_line_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_e_line_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `captured_underscore_lines` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_underscore_lines_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_underscore_lines_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `collection_import_error` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_collection_import_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_collection_import_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `collection_syntax_error` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_collection_syntax_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_collection_syntax_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `config_warning` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_config_warning_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_config_warning_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `conftest_setup_error` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_conftest_setup_error_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_conftest_setup_error_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `deep_assertion` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_deep_assertion_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_deep_assertion_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `dict_diff` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_dict_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_dict_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `dir_with_spaces` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_dir_with_spaces_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_dir_with_spaces_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `durations` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_durations_raw.txt &amp;&amp; pytest -q --tb=short --durations=2</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_durations_raw.txt &amp;&amp; rtk pytest -q --tb=short --durations=2</code> |
| `failure_with_warning` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_failure_with_warning_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_failure_with_warning_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `helper_module_lint` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_helper_module_lint_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_helper_module_lint_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `helper_module_raise` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_helper_module_raise_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_helper_module_raise_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `lint_location` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_lint_location_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_lint_location_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `long_param_id` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_long_param_id_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_long_param_id_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `missing_fixture` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_missing_fixture_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_missing_fixture_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `rst_heading_diff` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_rst_heading_diff_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_rst_heading_diff_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `single_e_raise` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_single_e_raise_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_single_e_raise_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `source_line_with_location` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_source_line_with_location_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_source_line_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `tb_line_setup_error` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_line_setup_error_raw.txt &amp;&amp; pytest -q --tb=line</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_line_setup_error_raw.txt &amp;&amp; rtk pytest -q --tb=line</code> |
| `tb_line_two_locations` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_line_two_locations_raw.txt &amp;&amp; pytest -q --tb=line</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_line_two_locations_raw.txt &amp;&amp; rtk pytest -q --tb=line</code> |
| `tb_long_helper_module` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_helper_module_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_helper_module_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_indented_e_source` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_indented_e_source_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_indented_e_source_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_locals_frame_repr` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_frame_repr_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_frame_repr_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals_named_e` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_named_e_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_named_e_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long_locals_with_location` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_with_location_raw.txt &amp;&amp; pytest -q --tb=long --showlocals</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_locals_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=long --showlocals</code> |
| `tb_long` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_source_comment` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_source_comment_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_source_comment_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_long_source_line_with_location` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_source_line_with_location_raw.txt &amp;&amp; pytest -q --tb=long</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_long_source_line_with_location_raw.txt &amp;&amp; rtk pytest -q --tb=long</code> |
| `tb_native_captured_log` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_native_captured_log_raw.txt &amp;&amp; pytest -q --tb=native</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_native_captured_log_raw.txt &amp;&amp; rtk pytest -q --tb=native</code> |
| `tb_native` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_native_raw.txt &amp;&amp; pytest -q --tb=native</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_native_raw.txt &amp;&amp; rtk pytest -q --tb=native</code> |
| `tb_no` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_no_raw.txt &amp;&amp; pytest -q --tb=no -rfExX</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_no_raw.txt &amp;&amp; rtk pytest -q --tb=no -rfExX</code> |
| `tb_short_source_comment` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_short_source_comment_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_tb_short_source_comment_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `test_named_collecting` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_test_named_collecting_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_test_named_collecting_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `two_captured_sections` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_two_captured_sections_raw.txt &amp;&amp; pytest -q --tb=short</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_two_captured_sections_raw.txt &amp;&amp; rtk pytest -q --tb=short</code> |
| `uv_run` | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/uv_run_pytest_failure.txt &amp;&amp; uv run pytest</code> | <code>export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/uv_run_pytest_failure.txt &amp;&amp; uv run rtk pytest</code> |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| fixtures | https://github.com/rtk-ai/rtk | `a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa` |
