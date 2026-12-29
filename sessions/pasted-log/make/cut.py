"""Keeps the end of each log, at most 30,000 bytes in whole lines, and says whether it can take part."""
import os, re, glob
os.makedirs('logs', exist_ok=True)
for p in sorted(glob.glob('raw/*.log')):
    b = open(p, 'rb').read()
    if len(b) > 30000:
        b = b[-30000:]; b = b[b.index(b'\n') + 1:]
    L = [l for l in b.split(b'\n') if l.strip()]; timed = sum(bool(re.search(rb'\d\d:\d\d:\d\d', l)) for l in L)
    ok = len(b) >= 3000 and timed * 2 >= len(L)
    try: b.decode()
    except UnicodeDecodeError: ok = False
    print(os.path.basename(p), len(b), len(L), timed, 'yes' if ok else 'NO')
    if ok: open('logs/' + os.path.basename(p), 'wb').write(b)
