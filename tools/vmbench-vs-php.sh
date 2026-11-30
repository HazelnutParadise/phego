#!/usr/bin/env bash
# Times the workload set of internal/runtime/testdata/vmbench/workloads.json
# with Phego (BenchmarkVMWorkloads) and with PHP (tools/php-vmbench.php in a
# pinned image) on the same machine, in alternating rounds, and writes each
# in Go's benchmark format plus a comparison table. PHP runs twice: as
# php -n, the Zend interpreter with OPcache off, which the table's ratio is
# against; and with OPcache and the tracing JIT on, for reference.
#
# Usage: vmbench-vs-php.sh NAME IMAGE ROUNDS OUT_DIR
#   NAME   prefix of the output files
#   IMAGE  the pinned PHP image of this machine's architecture
# Run from the repository root. Needs go, docker, python3 and benchstat on
# PATH. Writes OUT_DIR/NAME.{phego,php,phpjit,floor,benchstat}.txt and
# OUT_DIR/NAME.table.md. NAME.floor.txt is BenchmarkVMWorkloadFloor from the
# same test binary in the same rounds: the workloads written directly in Go
# and hand-compiled for an idealised interpreter, as bounds for the table.
#
# PHP times run() inside one process, so its start-up is not counted. A
# Phego op is one complete Run; the table subtracts the empty workload from
# every side before dividing by the element count. NAME.benchstat.txt
# compares the raw lines, without that subtraction: read the table for the
# ratio. Phego runs with GOMAXPROCS at its default, so Go's concurrent
# collector may use other cores; PHP is single-threaded.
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
echo "# commit $(git rev-parse HEAD)" > "$out/$name.floor.txt"
echo "# $image php -n tools/php-vmbench.php" > "$out/$name.php.txt"
jit=(-d opcache.enable_cli=1 -d opcache.jit=tracing -d opcache.jit_buffer_size=64M)
echo "# $image php -n ${jit[*]} tools/php-vmbench.php" > "$out/$name.phpjit.txt"
procs=$(getconf _NPROCESSORS_ONLN)
python3 - "$dir/workloads.json" > "$work/workloads.tsv" <<'PY'
import json, sys
for w in json.load(open(sys.argv[1])):
    print(w["name"], w["file"], w["elems"], w["want"], sep="\t")
PY
for ((round = 1; round <= rounds; round++)); do
  (cd internal/runtime && "$work/runtime.test" -test.run '^$' -test.bench '^BenchmarkVMWorkloads$' -test.benchmem -test.count 1) >> "$out/$name.phego.txt"
  (cd internal/runtime && "$work/runtime.test" -test.run '^$' -test.bench '^BenchmarkVMWorkloadFloor$' -test.count 1) >> "$out/$name.floor.txt"
  while IFS=$'\t' read -r sub file elems want; do
    docker run --rm --network none -v "$PWD:/r:ro" "$image" php -n /r/tools/php-vmbench.php "/r/$dir/$file" "$sub" "$elems" "$procs" VMWorkloads "$want" >> "$out/$name.php.txt"
    docker run --rm --network none -v "$PWD:/r:ro" "$image" php -n "${jit[@]}" /r/tools/php-vmbench.php "/r/$dir/$file" "$sub" "$elems" "$procs" VMWorkloads "$want" >> "$out/$name.phpjit.txt"
  done < "$work/workloads.tsv"
done
# The PHP lines carry no goos, goarch, pkg or cpu keys.
benchstat -ignore goos,goarch,pkg,cpu "phego=$out/$name.phego.txt" "php=$out/$name.php.txt" | tee "$out/$name.benchstat.txt"
python3 tools/vmbench_table.py "$dir/workloads.json" "$out/$name.phego.txt" "$out/$name.php.txt" "$out/$name.phpjit.txt" "$out/$name.floor.txt" | tee "$out/$name.table.md"
