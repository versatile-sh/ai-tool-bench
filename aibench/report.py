"""Render results as Markdown and as one chart; same result in, same bytes out."""
from html import escape

START, END = "<!-- results:start -->", "<!-- results:end -->"


def pct(value):
    return f"{value:+.1f}%" if value else "0.0%"


def primary(entry):
    return next(iter(entry["metrics"].items()))


def information(entry):
    if "facts_wanted" not in entry:
        return "not measured"
    kept, wanted = entry["facts_kept"], entry["facts_wanted"]
    return f"{kept} of {wanted} ({100 * kept / wanted:.1f}%)"


def hides(entry):
    return entry.get("facts_kept", 0) < entry.get("facts_wanted", 0)


def verdict(entry, s):
    """A saving that hides information is never shown as a clean win."""
    return s["verdict"] + (", but hides information" if hides(entry) else "")


def p_value(p):
    return "< 0.0001" if p < 0.0001 else f"{p:.4f}"


def _table(header, rows):
    out = ["| " + " | ".join(header) + " |", "|" + "---|" * len(header)]
    return out + ["| " + " | ".join(str(c) for c in r) + " |" for r in rows]


def summary(results):
    """The table of the README: one row per comparison, first metric only."""
    rows = []
    for r in results:
        for c in r["comparisons"]:
            metric, s = primary(c)
            rows.append([
                f"[{r['id']}](results/{r['id']}.md)", f"{c['arm']} vs {c['against']}", metric,
                f"**{pct(s['geomean_change_pct'])}**", f"{pct(s['ci95_pct'][0])} to {pct(s['ci95_pct'][1])}",
                f"{s['better']} / {s['worse']} / {s['equal']}", information(c), verdict(c, s),
            ])
    head = ["Case", "Comparison", "Metric", "Typical change", "95% interval", "Better / worse / equal", "Information still visible", "Verdict"]
    return "\n".join(_table(head, rows))


def case_page(r):
    """The full page of one case, every number included."""
    out = [f"# {r['title']}", "", f"**Question.** {r['question']}", "", f"**Limits.** {r['limits']}", ""]
    out += [f"**Evidence.** {r['evidence'].capitalize()}. The meaning of each kind is in [the method](../docs/METHOD.md#three-kinds-of-evidence).", ""]
    out += ["## Comparisons", ""]
    rows = []
    for c in r["comparisons"]:
        for metric, s in c["metrics"].items():
            rows.append([
                f"{c['arm']} vs {c['against']}", metric, f"{s['reference_total']:g}", f"{s['candidate_total']:g}",
                pct(s["total_change_pct"]), pct(s["median_change_pct"]), pct(s["geomean_change_pct"]),
                f"{pct(s['ci95_pct'][0])} to {pct(s['ci95_pct'][1])}", f"{s['better']} / {s['worse']} / {s['equal']}",
                p_value(s["sign_test_p"]), s["dropped"], verdict(c, s),
            ])
    out += _table(["Comparison", "Metric", "Total before", "Total after", "Total change", "Median change", "Typical change",
                   "95% interval", "Better / worse / equal", "Sign test p", "Pairs dropped", "Verdict"], rows)
    kept = [c for c in r["comparisons"] if "facts_wanted" in c]
    if kept:
        out += ["", "## Information still visible", ""]
        out += _table(["Arm", "Facts still present", "Same exit code as the original"],
                      [[c["arm"], information(c), f"{c['exit_codes_preserved']} of {len(r['items'])}"] for c in kept])
    if r["claims"]:
        out += ["", "## Published claims, recomputed", ""]
        out += _table(["Claim", "Published", "Recomputed", "Matches", "Published in"],
                      [[f"{c['arm']} vs {c['against']}, {c['metric']}, {c['stat']}", f"{c['published']:g}", f"{c['recomputed']:g}",
                        "yes" if c["matches"] else "**no**", c["where"]] for c in r["claims"]])
    if r["overhead"]:
        out += ["", "## Text the tool adds", ""]
        out += _table(["What", "Added once per", "Tokens"], [[o["name"], o["per"], o["tokens"]] for o in r["overhead"]])
    if r["economics"]:
        out += ["", "## Net effect over a conversation", "",
                "Unit: the price of one uncached input token. Positive is a gain. This is arithmetic on the measured sizes, "
                "with one text reply per turn; [how it is computed](../docs/METHOD.md#step-8-subtract-what-the-tool-itself-costs).", ""]
        turns = list(r["economics"][0]["net_by_turns"])
        out += _table(["Comparison", "Saved per reply", *[f"{t} turn{'s' if t != '1' else ''}" for t in turns], "Pays for itself at"],
                      [[f"{e['arm']} vs {e['against']}", f"{e['saved_tokens_per_item']:g} tokens",
                        *[f"{e['net_by_turns'][t]:+,.0f}" for t in turns],
                        f"turn {e['break_even_turns']}" if e["break_even_turns"] else "never, up to 2,000 turns"] for e in r["economics"]])
    metric = next(iter(r["items"][0]["metrics"]))
    names = list(r["items"][0]["metrics"][metric])
    facts = any("facts" in i for i in r["items"])
    out += ["", f"## Every item, in {metric}", ""]
    rows = []
    for i in r["items"]:
        row = [f"`{i['id']}`"] + ["no data" if i["metrics"][metric][n] is None else f"{i['metrics'][metric][n]:g}" for n in names]
        if facts:
            row += [f"{i['facts'][n]} of {i['facts']['wanted']}" for n in names]
        rows.append(row)
    out += _table(["Item", *names, *([f"{n}: facts" for n in names] if facts else [])], rows)
    out += ["", "## Pinned inputs", ""]
    out += _table(["Input", "Source", "Pin"], [[n, s["url"], f"`{s.get('commit') or s['sha256']}`"] for n, s in r["inputs"].items()])
    return "\n".join(out) + "\n"


CSS = """
text{font:14px ui-sans-serif,system-ui,sans-serif;fill:#1f2328}.m{fill:#59636e;font-size:12px}.h{font-weight:600}
.g{stroke:#d1d9e0}.z{stroke:#59636e}.b{fill:#0969da;stroke:#0969da}.n{fill:#8c959f;stroke:#8c959f}.o{fill:#bc4c00;stroke:#bc4c00}
@media(prefers-color-scheme:dark){text{fill:#e6edf3}.m{fill:#9198a1}.g{stroke:#30363d}.z{stroke:#9198a1}.b{fill:#58a6ff;stroke:#58a6ff}.n{fill:#7d8590;stroke:#7d8590}.o{fill:#db6d28;stroke:#db6d28}}
"""


def chart(results):
    """Typical change with its interval, one line per comparison."""
    left, width, step = 330, 880, 30
    low, high = -100, 20

    def x(v):
        return left + (max(low, min(high, v)) - low) / (high - low) * (width - left - 80)

    body, y = [], 62
    for r in results:
        body.append(f'<text class="h" x="16" y="{y}">{escape(r["id"])}</text>')
        body.append(f'<text class="m" x="{width - 16}" y="{y}" text-anchor="end">{escape(primary(r["comparisons"][0])[0])}</text>')
        y += step - 4
        for c in r["comparisons"]:
            s = primary(c)[1]
            cls = "o" if hides(c) else "b" if s["verdict"] in ("improves", "worsens") else "n"
            a, b, m = x(s["ci95_pct"][0]), x(s["ci95_pct"][1]), x(s["geomean_change_pct"])
            body.append(f'<text x="32" y="{y}">{escape(c["arm"])} vs {escape(c["against"])}</text>')
            body.append(f'<line class="{cls}" stroke-width="3" stroke-linecap="round" x1="{a:.1f}" x2="{b:.1f}" y1="{y - 5}" y2="{y - 5}"/>')
            body.append(f'<circle class="{cls}" cx="{m:.1f}" cy="{y - 5}" r="6"/>')
            body.append(f'<text x="{width - 16}" y="{y}" text-anchor="end">{pct(s["geomean_change_pct"])}</text>')
            y += step - 4
        y += 12
    grid = []
    for v in range(low, high + 1, 20):
        grid.append(f'<line class="{"g" if v else "z"}" x1="{x(v):.1f}" x2="{x(v):.1f}" y1="34" y2="{y - 20}"/>')
        grid.append(f'<text class="m" x="{x(v):.1f}" y="24" text-anchor="middle">{v:+d}%</text>' if v else
                    f'<text class="m" x="{x(v):.1f}" y="24" text-anchor="middle">same</text>')
    label = "Typical change of each comparison with its 95% interval. Left of the line is less."
    foot = f'<text class="m" x="16" y="{y + 4}">Dot: typical change. Bar: 95% interval. Blue: proven. Orange: smaller, but hides information. Grey: not proven or no change.</text>'
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {y + 20}" role="img" aria-label="{label}">'
            f"<title>{label}</title><style>{CSS}</style>" + "".join(grid + body) + foot + "</svg>\n")


def splice(readme, table):
    """Replace the generated block of the README."""
    head, _, rest = readme.partition(START)
    _, _, tail = rest.partition(END)
    return f"{head}{START}\n{table}\n{END}{tail}"
