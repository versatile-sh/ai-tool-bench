"""Run one case and return its result as plain data."""
import json
import re
import statistics

from . import stats
from .inputs import fetch_all
from .manifest import CaseError, need
from .metrics import measure
from .sandbox import run_stable

REPEATS = 3
MAX_CHARS = 30_000


def _context(case, inputs):
    source = case["source"]
    cwd = inputs[source["cwd"]] if "cwd" in source else case["dir"]
    path = [inputs[p.split("/")[0]].joinpath(*p.split("/")[1:]) for p in source.get("path", [])]
    return cwd, {"requires": source.get("requires", []), "path": path}


def _file(case, inputs, ref):
    root, _, rest = ref.partition(":")
    return (inputs[root] if rest else case["dir"]) / (rest or root)


def _command_samples(case, inputs):
    """Each item runs once per arm; {field} in the arm's command is replaced by the item's field."""
    cwd, kw = _context(case, inputs)
    for item in case["items"]:
        texts, exits = {}, {}
        for arm in case["arms"]:
            command = re.sub(r"\{(\w+)\}", lambda m: item[m.group(1)], arm["run"])
            text, code = run_stable(command, cwd, inputs, REPEATS, **kw)
            if item.get("sort_lines"):
                text = "\n".join(sorted(text.splitlines()))
            texts[arm["name"]], exits[arm["name"]] = [text], code
        base = next(a["name"] for a in case["arms"] if a["role"] == "baseline")
        need(len(texts[base][0]) <= MAX_CHARS, f"{item['id']}: baseline is over {MAX_CHARS} characters")
        for arm, code in exits.items():
            need(code == 0 or exits[base] != 0, f"{item['id']}: '{arm}' failed (exit {code}): {texts[arm][0][:200]}")
        yield item["id"], texts, exits, item.get("facts")


def _recorded_samples(case, inputs):
    """Recorded replies: {"prompts": [...], "arms": {arm: [text or [texts of repeated runs], ...]}}."""
    data = json.loads(_file(case, inputs, case["source"]["file"]).read_text())
    for i, prompt in enumerate(data["prompts"]):
        texts = {}
        for arm in case["arms"]:
            replies = data["arms"][arm.get("key", arm["name"])]
            need(len(replies) == len(data["prompts"]), f"{arm['name']}: replies and prompts differ in count")
            texts[arm["name"]] = replies[i] if isinstance(replies[i], list) else [replies[i]]
        yield prompt[:80], texts, {}, None


def _measured(case, inputs):
    make = _command_samples if case["source"]["evidence"] == "executed" else _recorded_samples
    for item_id, texts, exits, facts in make(case, inputs):
        need(all(t.strip() for runs in texts.values() for t in runs), f"{item_id}: an arm produced no text")
        row = {"id": item_id, "metrics": {}}
        for spec in case["metrics"]:
            row["metrics"][spec["name"]] = {
                arm: statistics.median([measure(spec, t) for t in runs]) for arm, runs in texts.items()
            }
        if exits:
            row["exit_codes"] = exits
        if facts:
            base = next(a["name"] for a in case["arms"] if a["role"] == "baseline")
            wanted = sorted(set(re.findall(facts, texts[base][0], re.M)))
            need(wanted, f"{item_id}: the facts pattern matches nothing in the baseline")
            row["facts"] = {"wanted": len(wanted)} | {
                arm: sum(f in runs[0] for f in wanted) for arm, runs in texts.items()
            }
        yield row


def _published(case, inputs):
    """Read numbers from a public report with one regular expression; groups are id and metric__arm."""
    text = _file(case, inputs, case["source"]["file"]).read_text()
    for m in re.finditer(case["source"]["pattern"], text, re.M | re.X):
        row = {"id": m["id"], "metrics": {}}
        for spec in case["metrics"]:
            row["metrics"][spec["name"]] = {}
            for arm in case["arms"]:
                try:
                    value = float(m[f"{spec['name']}__{arm['name']}".replace("-", "_")])
                except (TypeError, ValueError):
                    value = None
                row["metrics"][spec["name"]][arm["name"]] = value
        yield row


def _overhead(case, inputs):
    out = []
    for spec in case.get("overhead", []):
        cwd, kw = _context(case, inputs)
        text, code = run_stable(spec["run"], cwd, inputs, REPEATS, stdin=spec.get("stdin", ""), **kw)
        need(code == 0, f"overhead '{spec['name']}' exited {code}: {text[:200]}")
        for key in spec.get("json_path", []):
            text = (json.loads(text) if isinstance(text, str) else text)[key]
        out.append({"name": spec["name"], "per": spec["per"], "tokens": measure({"name": "tokens"}, text)})
    return out


def _economics(spec, comparisons, overhead):
    row = next(c for c in comparisons if c["arm"] == spec["arm"] and c["against"] == spec["against"])["metrics"]["tokens"]
    kw = {
        "saved": (row["reference_total"] - row["candidate_total"]) / row["n"],
        "side": spec["side"], "price": spec["price"],
        "session_overhead": sum(o["tokens"] for o in overhead if o["per"] == "session"),
        "turn_overhead": sum(o["tokens"] for o in overhead if o["per"] == "turn"),
    }
    return {
        "arm": spec["arm"], "against": spec["against"],
        "saved_tokens_per_item": round(kw["saved"], 1), "side": kw["side"], "price": kw["price"],
        "session_overhead_tokens": kw["session_overhead"], "turn_overhead_tokens": kw["turn_overhead"],
        "break_even_turns": stats.break_even(**kw),
        "net_by_turns": {str(t): stats.session_net(turns=t, **kw) for t in (1, 10, 50, 200)},
    }


def _claims(case, comparisons):
    out = []
    for c in case.get("claims", []):
        found = next(x for x in comparisons if x["arm"] == c["arm"] and x["against"] == c["against"])
        got = found["metrics"][c["metric"]][c["stat"]]
        out.append({**c, "recomputed": got, "matches": abs(got - c["published"]) <= c["tolerance"]})
    return out


def run_case(case):
    """Fetch, measure, compare; every value in the result is reproducible byte for byte."""
    inputs = fetch_all(case)
    published = case["source"]["evidence"] == "published"
    rows = list((_published if published else _measured)(case, inputs))
    need(len(rows) == case["expect_items"], f"{case['id']}: read {len(rows)} items, expected {case['expect_items']}")
    comparisons = []
    for c in case["comparisons"]:
        entry = {"arm": c["arm"], "against": c["against"], "metrics": {}}
        for spec in case["metrics"]:
            pairs = [(r["metrics"][spec["name"]][c["against"]], r["metrics"][spec["name"]][c["arm"]]) for r in rows]
            entry["metrics"][spec["name"]] = stats.paired(pairs, spec.get("better", "lower"))
        with_facts = [r["facts"] for r in rows if "facts" in r]
        if with_facts:
            entry["facts_kept"] = sum(f[c["arm"]] for f in with_facts)
            entry["facts_wanted"] = sum(f["wanted"] for f in with_facts)
        coded = [r["exit_codes"] for r in rows if "exit_codes" in r]
        if coded:
            entry["exit_codes_preserved"] = sum(e[c["arm"]] == e[c["against"]] for e in coded)
        comparisons.append(entry)
    overhead = _overhead(case, inputs)
    keep = ("id", "title", "question", "limits")
    return {
        **{k: case[k] for k in keep}, "evidence": case["source"]["evidence"],
        "inputs": case.get("inputs", {}), "comparisons": comparisons,
        "overhead": overhead, "economics": [_economics(e, comparisons, overhead) for e in case.get("economics", [])],
        "claims": _claims(case, comparisons), "items": rows,
    }


__all__ = ["run_case", "CaseError"]
