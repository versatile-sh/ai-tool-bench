"""Each test names the wrong conclusion it prevents."""
import json
import tempfile
import unittest
from pathlib import Path

from aibench import engine, report, sandbox, stats
from aibench.manifest import CaseError, load
from aibench.record import record

PRICE = {"output": 5.0, "cache_write": 1.25, "cache_read": 0.1}


def case(folder, tool, facts="fact = '(needle)'", text="hay needle hay needle"):
    path = Path(folder, "demo")
    path.mkdir(exist_ok=True)
    (path / "in.txt").write_text(text)
    (path / "case.toml").write_text(f'''
id = "demo"
title = "t"
question = "q"
limits = "l"
expect_items = 1
[source]
evidence = "executed"
[[arms]]
name = "raw"
role = "baseline"
run = "cat in.txt"
[[arms]]
name = "tool"
role = "candidate"
run = """{tool}"""
[[comparisons]]
arm = "tool"
against = "raw"
[[metrics]]
name = "bytes"
[[metrics]]
name = "words"
command = "wc -w"
[[items]]
id = "one"
{facts.replace("fact ", "facts ")}
''')
    return load(path)


class Engine(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.tmp = tmp.name

    def run_tool(self, tool, **kw):
        return engine.run_case(case(self.tmp, tool, **kw))["comparisons"][0]

    def test_a_tool_that_does_nothing_shows_no_change(self):
        got = self.run_tool("cat in.txt")
        self.assertEqual(got["metrics"]["bytes"]["geomean_change_pct"], 0.0)
        self.assertEqual(got["metrics"]["bytes"]["verdict"], "no change")

    def test_a_tool_that_deletes_information_is_caught(self):
        self.assertEqual(self.run_tool("head -c 3 in.txt")["facts_kept"], 0)

    def test_a_metric_can_be_any_command(self):
        self.assertEqual(self.run_tool("echo needle")["metrics"]["words"]["candidate_total"], 1)

    def test_a_failing_tool_is_not_a_saving(self):
        with self.assertRaisesRegex(CaseError, "failed"):
            self.run_tool("echo error; exit 3")

    def test_an_empty_output_is_not_a_saving(self):
        with self.assertRaisesRegex(CaseError, "no text"):
            self.run_tool("true")

    def test_an_output_that_varies_is_refused(self):
        with self.assertRaisesRegex(CaseError, "not deterministic"):
            self.run_tool("head -c 16 /dev/urandom | od -An -tx1")

    def test_a_facts_pattern_that_matches_nothing_is_refused(self):
        with self.assertRaisesRegex(CaseError, "matches nothing"):
            self.run_tool("cat in.txt", facts="fact = '(absent)'")

    def test_an_oversized_sample_is_refused(self):
        with self.assertRaisesRegex(CaseError, "over 30000"):
            self.run_tool("cat in.txt", text="needle " * 5000)

    def test_a_branch_name_is_not_a_pin(self):
        path = Path(case(self.tmp, "cat in.txt")["dir"])
        manifest = path / "case.toml"
        manifest.write_text(manifest.read_text() + '\n[inputs.x]\nkind = "git"\nurl = "u"\ncommit = "main"\n')
        with self.assertRaisesRegex(CaseError, "pin a full commit"):
            load(path)


class Clock(unittest.TestCase):
    def test_relative_dates_do_not_depend_on_today(self):
        make = (
            "git init -q r && cd r && GIT_AUTHOR_DATE='@{0} +0000' GIT_COMMITTER_DATE='@{0} +0000' "
            "git -c user.name=a -c user.email=a@b commit -q --allow-empty -m x && git log --format=%ar"
        )
        with tempfile.TemporaryDirectory() as tmp:
            text, code = sandbox.run(make.format(sandbox.NOW - 3 * 86400), tmp, {})
        self.assertEqual((text, code), ("3 days ago\n", 0))


class Recording(unittest.TestCase):
    def test_a_recorded_command_becomes_a_replayable_file(self):
        with tempfile.TemporaryDirectory() as tmp:
            plan = Path(tmp, "record.toml")
            plan.write_text('''
runs = 2
prompts = ["a", "b"]
[[arms]]
name = "plain"
run = 'echo "long answer to $PROMPT"'
[[arms]]
name = "short"
run = 'echo "$PROMPT"'
''')
            data = json.loads(record(plan).read_text())
        self.assertEqual(data["arms"]["short"], [["a\n", "a\n"], ["b\n", "b\n"]])
        self.assertEqual(data["prompts"], ["a", "b"])


class Statistics(unittest.TestCase):
    def test_sign_test_matches_the_binomial_by_hand(self):
        self.assertAlmostEqual(stats.sign_test(10, 0), 2 / 1024)
        self.assertEqual(stats.sign_test(5, 5), 1.0)
        self.assertEqual(stats.sign_test(0, 0), 1.0)

    def test_one_huge_item_does_not_decide_the_typical_change(self):
        got = stats.paired([(100_000, 1_000)] + [(100, 100)] * 9)
        self.assertLess(got["total_change_pct"], -97)
        self.assertEqual(got["median_change_pct"], 0.0)
        self.assertEqual(got["verdict"], "not proven")

    def test_a_missing_side_is_dropped_and_counted(self):
        got = stats.paired([(10, 5), (None, 5), (0, 5)])
        self.assertEqual((got["n"], got["dropped"]), (1, 2))

    def test_an_increase_is_reported_as_worse(self):
        self.assertEqual(stats.paired([(10, 20)] * 10)["verdict"], "worsens")

    def test_net_effect_of_one_turn_by_hand(self):
        net = stats.session_net(saved=100, side="output", session_overhead=200, turn_overhead=10, price=PRICE, turns=1)
        self.assertEqual(net, 100 * 5 - 200 * 1.25 - 10 * 1.25)

    def test_net_effect_of_two_turns_by_hand(self):
        net = stats.session_net(saved=100, side="output", session_overhead=200, turn_overhead=10, price=PRICE, turns=2)
        by_hand = (100 * 5 + 100 * 1.25) + 100 * 5 - 200 * (1.25 + 0.1) - 10 * (1.25 + 0.1) - 10 * 1.25
        self.assertAlmostEqual(net, by_hand)

    def test_no_saving_never_pays_for_itself(self):
        self.assertIsNone(stats.break_even(saved=0, side="output", session_overhead=1, turn_overhead=0, price=PRICE))


class Report(unittest.TestCase):
    def test_a_saving_that_hides_information_is_not_a_clean_win(self):
        text = report.verdict({"facts_kept": 1, "facts_wanted": 2}, {"verdict": "improves"})
        self.assertIn("hides information", text)

    def test_the_readme_block_is_replaced_not_appended(self):
        once = report.splice(f"a\n{report.START}\nold\n{report.END}\nb", "new")
        self.assertEqual(once, f"a\n{report.START}\nnew\n{report.END}\nb")
        self.assertEqual(report.splice(once, "new"), once)


if __name__ == "__main__":
    unittest.main()
