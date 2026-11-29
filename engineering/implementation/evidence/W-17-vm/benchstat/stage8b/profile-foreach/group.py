import sys, re
cats = {
 'resume': re.compile(r'\.(gen[A-Z]\w*|iterNextGenerator|iterResumed|genNeedsInit|exitCodeOf)$'),
 'fetch': re.compile(r'\.(iterFetchGenerator|iterFetched|iterStore|iterNextTraversable|iterKeyTraversable|objIterOf|iterNext)$'),
 'yield': re.compile(r'\.yield$'),
 'heap': re.compile(r'\(\*heap\)|maps\.|mapaccess|memhash'),
}
tot = 0; sums = {}
for line in open(sys.argv[1]):
    m = re.match(r'\s*([\d.]+)(ms|s)\s+[\d.]+%\s+[\d.]+%\s+[\d.]+m?s\s+[\d.]+%\s+(\S+)', line)
    if not m: continue
    v = float(m.group(1)) * (1 if m.group(2) == 'ms' else 1000)
    name = m.group(3)
    tot += v
    c = 'vm (loop and value ops)'
    for k, r in cats.items():
        if r.search(name): c = k; break
    if 'vmState' not in name and c == 'vm (loop and value ops)' and not name.startswith('github.com'):
        c = 'go runtime'
    sums[c] = sums.get(c, 0) + v
runs, elems = float(sys.argv[2]), float(sys.argv[3])
for k, v in sorted(sums.items(), key=lambda x: -x[1]):
    print('%-26s %6.0f ms  %5.1f%%  %6.1f ns/elem' % (k, v, 100*v/tot, v*1e6/runs/elems))
print('total %.0f ms, %.1f ns/elem' % (tot, tot*1e6/runs/elems))
