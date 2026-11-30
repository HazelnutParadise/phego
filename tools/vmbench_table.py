#!/usr/bin/env python3
"""Prints the Phego / PHP table of one tools/vmbench-vs-php.sh run.

Usage: vmbench_table.py WORKLOADS_JSON PHEGO_BENCH PHP_BENCH [PHP_JIT_BENCH [FLOOR_BENCH]]

For every workload it takes the median ns/op of each side over the rounds,
subtracts that side's median for the empty workload (what one run costs
with no work) and divides by the workload's element count. The ratio is
Phego's time per element over PHP's, PHP being php -n: the Zend
interpreter with OPcache off. PHP_JIT_BENCH adds PHP with OPcache and the
tracing JIT on, for reference.

The target column is 0.2 times PHP's time per element: the W-17 stage 9B
acceptance bound, which every workload must be at or under on amd64 and
arm64. FLOOR_BENCH (BenchmarkVMWorkloadFloor) adds two bounds measured in
the same rounds: the workload written directly in Go, and hand-compiled
for an idealised Go interpreter. They time a bare function, so nothing is
subtracted from them.
"""
import json
import re
import statistics
import sys

RAW = {}
LINE = re.compile(r"^BenchmarkVMWorkloads/(\S+?)-\d+\s+\d+\s+([0-9.]+) ns/op")


def medians(path):
    samples = {}
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = LINE.match(line)
            if m:
                samples.setdefault(m.group(1), []).append(float(m.group(2)))
    RAW[path] = samples
    return {name: statistics.median(v) for name, v in samples.items()}, {
        name: len(v) for name, v in samples.items()
    }


FLOOR = re.compile(r"^BenchmarkVMWorkloadFloor/(native|interp)/(\S+?)-\d+\s+\d+\s+([0-9.]+) ns/op")
TARGET = 0.2


def floors(path):
    samples = {}
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = FLOOR.match(line)
            if m:
                samples.setdefault((m.group(1), m.group(2)), []).append(float(m.group(3)))
    return {key: statistics.median(v) for key, v in samples.items()}


def main():
    workloads_path, phego_path, php_path = sys.argv[1:4]
    jit, jit_n = medians(sys.argv[4]) if len(sys.argv) > 4 else ({}, {})
    floor = floors(sys.argv[5]) if len(sys.argv) > 5 else {}
    with open(workloads_path, encoding="utf-8") as f:
        workloads = json.load(f)
    phego, phego_n = medians(phego_path)
    php, php_n = medians(php_path)
    missing = [w["name"] for w in workloads if w["name"] not in phego or w["name"] not in php]
    if missing:
        sys.exit("no samples for: " + ", ".join(missing))
    head = "| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |"
    rule = "|---|---:|---:|---:|---:|---:|"
    if jit:
        head += " PHP JIT ns/elem | Phego / PHP JIT |"
        rule += "---:|---:|"
    head += " target ns/elem | met |"
    rule += "---:|---|"
    if floor:
        head += " Go native ns/elem | ideal interpreter ns/elem |"
        rule += "---:|---:|"
    print(head)
    print(rule)
    unmet = []
    for w in workloads:
        name = w["name"]
        if name == "empty":
            continue
        a = (phego[name] - phego["empty"]) / w["elems"]
        b = (php[name] - php["empty"]) / w["elems"]
        ratio = f"{a / b:.1f}x" if b > 0 else "n/a"
        row = f"| {name} | {w['elems']} | {a:.1f} | {b:.1f} | {ratio} | {phego_n[name]}/{php_n[name]} |"
        if jit:
            if name in jit and "empty" in jit:
                c = (jit[name] - jit["empty"]) / w["elems"]
                row += f" {c:.1f} | {a / c:.1f}x |" if c > 0 else f" {c:.1f} | n/a |"
            else:
                row += " n/a | n/a |"
        # Met only if Phego's slowest round is within the bound of PHP's
        # fastest round: medians alone would flip with noise at the edge.
        pr, hr = RAW[phego_path], RAW[php_path]
        a_hi = (max(pr[name]) - min(pr["empty"])) / w["elems"]
        b_lo = (min(hr[name]) - max(hr["empty"])) / w["elems"]
        met = b_lo > 0 and 0 <= a_hi <= TARGET * b_lo
        if not met:
            unmet.append(name)
        row += f" {TARGET * b:.2f} | {'yes' if met else 'no'} |"
        if floor:
            for kind in ("native", "interp"):
                v = floor.get((kind, name))
                row += f" {v / w['elems']:.2f} |" if v is not None else " |"
        print(row)
    print()
    print("A workload meets the target when Phego's slowest round is at most 0.2 times PHP's fastest round.")
    print(f"Target: Phego at most {TARGET} times php -n on every workload. Not met: {', '.join(unmet) if unmet else 'none'}.")
    print("PHP is php -n (the Zend interpreter, OPcache off); PHP JIT is the same binary with OPcache and the tracing JIT on.")
    print(f"One run with no work (empty): Phego {phego['empty']:.0f} ns, PHP {php['empty']:.0f} ns.")


if __name__ == "__main__":
    main()
