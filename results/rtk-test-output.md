# rtk 1.4.0 on failing pytest runs

**Question.** When tests fail, how much smaller is the report, and are the names of the failing tests still in it?

**Limits.** The captured outputs come from rtk's own test suite, so the vendor chose them. Every pytest capture there that names a failing test is included. They are short; long real reports may compress differently.

**Evidence.** Executed. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).

## Comparisons

| Comparison | Metric | Total before | Total after | Total change | Median change | Typical change | 95% interval | Better / worse / equal | Sign test p | Pairs dropped | Verdict |
|---|---|---|---|---|---|---|---|---|---|---|---|
| rtk vs raw | tokens | 7978 | 2583 | -67.6% | -33.8% | -48.8% | -61.8% to -35.6% | 29 / 1 / 0 | < 0.0001 | 0 | improves |
| rtk vs raw | tokens_cl100k | 7922 | 2565 | -67.6% | -33.4% | -48.5% | -61.6% to -35.1% | 29 / 1 / 0 | < 0.0001 | 0 | improves |
| rtk vs raw | bytes | 32533 | 7436 | -77.1% | -61.0% | -67.2% | -74.8% to -59.5% | 30 / 0 / 0 | < 0.0001 | 0 | improves |

## Information still visible

| Arm | Facts still present | Same exit code as the original |
|---|---|---|
| rtk | 33 of 33 (100.0%) | 30 of 30 |

## Every item, in tokens

| Item | raw | rtk | raw: facts | rtk: facts |
|---|---|---|---|---|
| `captured_dict_diff` | 167 | 120 | 1 of 1 | 1 of 1 |
| `captured_e_line` | 86 | 60 | 1 of 1 | 1 of 1 |
| `captured_underscore_lines` | 184 | 139 | 2 of 2 | 2 of 2 |
| `config_warning` | 183 | 67 | 1 of 1 | 1 of 1 |
| `deep_assertion` | 171 | 111 | 1 of 1 | 1 of 1 |
| `dict_diff` | 143 | 120 | 1 of 1 | 1 of 1 |
| `dir_with_spaces` | 117 | 101 | 1 of 1 | 1 of 1 |
| `durations` | 110 | 58 | 1 of 1 | 1 of 1 |
| `failure_with_warning` | 195 | 107 | 1 of 1 | 1 of 1 |
| `helper_module_lint` | 86 | 69 | 1 of 1 | 1 of 1 |
| `helper_module_raise` | 114 | 96 | 1 of 1 | 1 of 1 |
| `lint_location` | 106 | 93 | 1 of 1 | 1 of 1 |
| `long_param_id` | 234 | 181 | 1 of 1 | 1 of 1 |
| `rst_heading_diff` | 107 | 88 | 1 of 1 | 1 of 1 |
| `single_e_raise` | 51 | 52 | 1 of 1 | 1 of 1 |
| `source_line_with_location` | 111 | 72 | 1 of 1 | 1 of 1 |
| `tb_long_helper_module` | 152 | 53 | 1 of 1 | 1 of 1 |
| `tb_long_indented_e_source` | 125 | 91 | 1 of 1 | 1 of 1 |
| `tb_long_locals_frame_repr` | 183 | 58 | 1 of 1 | 1 of 1 |
| `tb_long_locals_named_e` | 145 | 98 | 1 of 1 | 1 of 1 |
| `tb_long_locals` | 151 | 53 | 1 of 1 | 1 of 1 |
| `tb_long_locals_with_location` | 181 | 65 | 1 of 1 | 1 of 1 |
| `tb_long` | 165 | 133 | 2 of 2 | 2 of 2 |
| `tb_long_source_comment` | 167 | 65 | 1 of 1 | 1 of 1 |
| `tb_long_source_line_with_location` | 159 | 65 | 1 of 1 | 1 of 1 |
| `tb_native_captured_log` | 970 | 47 | 1 of 1 | 1 of 1 |
| `tb_native` | 3096 | 120 | 2 of 2 | 2 of 2 |
| `tb_short_source_comment` | 108 | 69 | 1 of 1 | 1 of 1 |
| `test_named_collecting` | 98 | 78 | 1 of 1 | 1 of 1 |
| `two_captured_sections` | 113 | 54 | 1 of 1 | 1 of 1 |

## Pinned inputs

| Input | Source | Pin |
|---|---|---|
| rtk | https://github.com/rtk-ai/rtk/releases/download/v1.4.0/rtk-oss-x86_64-unknown-linux-musl.tar.gz | `73a40ba6c7a1c4d2dc92f59976dfb043203e52d714d20efc906297a254a7a838` |
| fixtures | https://github.com/rtk-ai/rtk | `a73d9bb7546d175c1fcf2cf3bc9a0dd3e1bd6caa` |
