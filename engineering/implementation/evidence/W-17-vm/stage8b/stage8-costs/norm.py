import re, sys
for line in open(sys.argv[1]):
    if line.startswith('TEXT'):
        print('TEXT', line.split()[1]); continue
    f = [x for x in line.rstrip('\n').split('\t') if x.strip()]
    if len(f) < 4: continue
    src, addr, hexb, ins = f[0].strip(), f[1], f[2], f[3]
    ins = re.sub(r'0x[0-9a-f]+', 'X', ins)
    print(src.split('/')[-1], ins)
