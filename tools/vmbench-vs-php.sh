#!/usr/bin/env bash
# Times the workload set of internal/runtime/testdata/vmbench/workloads.json
# with Phego (BenchmarkVMWorkloads) and with PHP (tools/php-vmbench.php in a
# pinned image, php -n) on the same machine, in alternating rounds, and
# writes both in Go's benchmark format plus a comparison table.
#
# Usage: vmbench-vs-php.sh NAME IMAGE ROUNDS OUT_DIR
#   NAME   prefix of the output files
#   IMAGE  the pinned PHP image of this machine's architecture
# Run from the repository root. Needs go, docker, python3 and benchstat on
# PATH. Writes OUT_DIR/NAME.{phego,php,benchstat}.txt and OUT_DIR/NAME.table.md.
#
# PHP times run() inside one process, so its start-up is not counted. A
# Phego op is one complete Run; the table subtracts the empty workload from
# both sides before dividing by the element count.
set -euo pipefail
name=$1 image=$2 rounds=$3 out=$4
dir=internal/runtime/testdata/vmbench
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
CGO_ENABLED=0 go test -c -o "$work/runtime.test" ./internal/runtime
# Not "key: value" lines: benchstat would read those as configuration.
echo "# commit $(git rev-parse HEAD)" > "$out/$name.phego.txt"
echo "# $image php -n tools/php-vmbench.php" > "$out/$name.php.txt"
procs=$(getconf _NPROCESSORS_ONLN)
python3 - "$dir/workloads.json" > "$work/workloads.tsv" <<'PY'
import json, sys
for w in json.load(open(sys.argv[1])):
    print(w["name"], w["file"], w["elems"], w["want"], sep="\t")
PY
for ((round = 1; round <= rounds; round++)); do
  (cd internal/runtime && "$work/runtime.test" -test.run '^$' -test.bench '^BenchmarkVMWorkloads$' -test.benchmem -test.count 1) >> "$out/$name.phego.txt"
  while IFS=$'\t' read -r sub file elems want; do
    docker run --rm --network none -v "$PWD:/r:ro" "$image" php -n /r/tools/php-vmbench.php "/r/$dir/$file" "$sub" "$elems" "$procs" VMWorkloads "$want" >> "$out/$name.php.txt"
  done < "$work/workloads.tsv"
done
# The PHP lines carry no goos, goarch, pkg or cpu keys.
benchstat -ignore goos,goarch,pkg,cpu "phego=$out/$name.phego.txt" "php=$out/$name.php.txt" | tee "$out/$name.benchstat.txt"
python3 tools/vmbench_table.py "$dir/workloads.json" "$out/$name.phego.txt" "$out/$name.php.txt" | tee "$out/$name.table.md"
