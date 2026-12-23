"""Command line: run, verify, record."""
import argparse
import json
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from . import report
from .engine import run_case
from .manifest import CaseError, load
from .record import plan, record

ROOT = Path(__file__).resolve().parent.parent
ORDER = ["calibration", "rtk-commands", "rtk-test-output", "caveman-replies", "ponytail-agentic", "ponytail-controls"]


def case_ids():
    """Known cases first, in reading order, then any new one by name."""
    found = sorted(p.parent.name for p in (ROOT / "cases").glob("*/case.toml"))
    return [c for c in ORDER if c in found] + [c for c in found if c not in ORDER]


def dump(result):
    return json.dumps(result, indent=1, ensure_ascii=False) + "\n"


def build(ids):
    """Run the cases and return {relative path: content}; the README and the chart need every case."""
    with ThreadPoolExecutor(3) as pool:
        results = list(pool.map(lambda i: run_case(load(ROOT / "cases" / i)), ids))
    files = {}
    for r in results:
        files[f"results/{r['id']}.json"] = dump(r)
        files[f"results/{r['id']}.md"] = report.case_page(r)
    if ids == case_ids():
        files["docs/results.svg"] = report.chart(results)
        files["README.md"] = report.splice((ROOT / "README.md").read_text(), report.summary(results))
    return results, files


def show(results):
    for r in results:
        print(f"\n{r['id']}: {r['title']}")
        for c in r["comparisons"]:
            metric, s = report.primary(c)
            print(f"  {c['arm']} vs {c['against']}: {metric} {report.pct(s['geomean_change_pct'])} "
                  f"[{s['ci95_pct'][0]:+.1f}, {s['ci95_pct'][1]:+.1f}], visible information {report.information(c)}, {report.verdict(c, s)}")
        for c in r["claims"]:
            if not c["matches"]:
                print(f"  CLAIM DOES NOT MATCH: {c['arm']} {c['metric']} published {c['published']}, recomputed {c['recomputed']}")


def main(argv=None):
    parser = argparse.ArgumentParser(prog="aibench", description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    for name, text in (("run", "measure and write results/"), ("verify", "measure again and fail on any different byte")):
        p = sub.add_parser(name, help=text)
        p.add_argument("cases", nargs="*", help="case ids; all when empty")
    p = sub.add_parser("record", help="record the replies of any command; may cost money")
    p.add_argument("plan", help="path of a record.toml")
    p.add_argument("--yes", action="store_true", help="really make the calls")
    args = parser.parse_args(argv)
    try:
        if args.action == "record":
            _, calls = plan(args.plan)
            if not args.yes:
                print(f"This makes {calls} calls to the commands in {args.plan}. Add --yes to run it.")
                return 2
            print(f"wrote {record(args.plan)}")
            return 0
        results, files = build(args.cases or case_ids())
        show(results)
        if args.action == "run":
            for name, content in files.items():
                (ROOT / name).write_text(content)
            return 0
        stale = [n for n, c in files.items() if not (ROOT / n).exists() or (ROOT / n).read_text() != c]
        print(f"\n{len(files) - len(stale)} of {len(files)} files identical to the published ones")
        for name in stale:
            print(f"DIFFERENT: {name}")
        return 1 if stale else 0
    except CaseError as err:
        print(f"refused: {err}", file=sys.stderr)
        return 1
