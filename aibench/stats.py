"""Paired statistics with a fixed seed."""
import math
import random
import statistics

SEED = 20261223
RESAMPLES = 10_000


def change(value):
    """A ratio as a signed percentage: 0.8 becomes -20.0."""
    return round((value - 1) * 100, 1)


def sign_test(wins, losses):
    """Exact two-sided sign test; ties carry no information and are left out."""
    n = wins + losses
    if n == 0:
        return 1.0
    tail = sum(math.comb(n, k) for k in range(min(wins, losses) + 1)) / 2**n
    return min(1.0, 2 * tail)


def paired(pairs, better="lower"):
    """Summarise (reference, candidate) pairs; a pair with a missing or zero side is dropped and counted."""
    usable = [(a, b) for a, b in pairs if a and b]
    out = {"n": len(usable), "dropped": len(pairs) - len(usable)}
    if not usable:
        return out
    ratios = [b / a for a, b in usable]
    logs = [math.log(r) for r in ratios]
    rng = random.Random(SEED)
    n = len(logs)
    boots = sorted(sum(logs[int(rng.random() * n)] for _ in range(n)) / n for _ in range(RESAMPLES))
    less, more = sum(r < 1 for r in ratios), sum(r > 1 for r in ratios)
    wins, losses = (less, more) if better == "lower" else (more, less)
    low, high = math.exp(boots[int(RESAMPLES * 0.025)]), math.exp(boots[int(RESAMPLES * 0.975) - 1])
    p = sign_test(wins, losses)
    helped = high < 1 if better == "lower" else low > 1
    hurt = low > 1 if better == "lower" else high < 1
    out |= {
        "reference_total": round(sum(a for a, _ in usable), 4),
        "candidate_total": round(sum(b for _, b in usable), 4),
        "total_change_pct": change(sum(b for _, b in usable) / sum(a for a, _ in usable)),
        "median_change_pct": change(statistics.median(ratios)),
        "geomean_change_pct": change(math.exp(sum(logs) / n)),
        "ci95_pct": [change(low), change(high)],
        "better": wins, "worse": losses, "equal": n - wins - losses,
        "sign_test_p": round(p, 4),
        "verdict": "no change" if wins == losses == 0 else "improves" if helped and p < 0.05 else "worsens" if hurt and p < 0.05 else "not proven",
    }
    return out


def session_net(saved, side, session_overhead, turn_overhead, price, turns):
    """Net saving of a session, in units of one uncached input token (positive is a gain)."""
    write, read, output = price["cache_write"], price["cache_read"], price["output"]
    net = -session_overhead * (write + read * (turns - 1))
    for t in range(1, turns + 1):
        later = read * max(0, turns - t - 1) + (write if t < turns else 0)
        if side == "output":
            net += saved * (output + later)
        else:
            net += saved * (write + read * (turns - t))
        net -= turn_overhead * (write + read * (turns - t))
    return round(net, 1)


def break_even(limit=2000, **kw):
    """First session length, in turns, with a positive net; None when there is none up to the limit."""
    return next((t for t in range(1, limit + 1) if session_net(turns=t, **kw) > 0), None)
