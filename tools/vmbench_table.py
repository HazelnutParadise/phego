#!/usr/bin/env python3
"""Prints the Phego / PHP table of one tools/vmbench-vs-php.sh run.

Usage: vmbench_table.py WORKLOADS_JSON PHEGO_BENCH PHP_BENCH

For every workload it takes the median ns/op of each side over the rounds,
subtracts that side's median for the empty workload (what one run costs
with no work) and divides by the workload's element count. The ratio is
Phego's time per element over PHP's.
"""
import json
import re
import statistics
import sys

LINE = re.compile(r"^BenchmarkVMWorkloads/(\S+?)-\d+\s+\d+\s+([0-9.]+) ns/op")


def medians(path):
    samples = {}
    with open(path, encoding="utf-8") as f:
        for line in f:
            m = LINE.match(line)
            if m:
                samples.setdefault(m.group(1), []).append(float(m.group(2)))
    return {name: statistics.median(v) for name, v in samples.items()}, {
        name: len(v) for name, v in samples.items()
    }


def main():
    workloads_path, phego_path, php_path = sys.argv[1:4]
    with open(workloads_path, encoding="utf-8") as f:
        workloads = json.load(f)
    phego, phego_n = medians(phego_path)
    php, php_n = medians(php_path)
    missing = [w["name"] for w in workloads if w["name"] not in phego or w["name"] not in php]
    if missing:
        sys.exit("no samples for: " + ", ".join(missing))
    print("| workload | elements | Phego ns/elem | PHP ns/elem | Phego / PHP | rounds |")
    print("|---|---:|---:|---:|---:|---:|")
    for w in workloads:
        name = w["name"]
        if name == "empty":
            continue
        a = (phego[name] - phego["empty"]) / w["elems"]
        b = (php[name] - php["empty"]) / w["elems"]
        ratio = f"{a / b:.1f}x" if b > 0 else "n/a"
        print(f"| {name} | {w['elems']} | {a:.1f} | {b:.1f} | {ratio} | {phego_n[name]}/{php_n[name]} |")
    print()
    print(f"One run with no work (empty): Phego {phego['empty']:.0f} ns, PHP {php['empty']:.0f} ns.")


if __name__ == "__main__":
    main()
