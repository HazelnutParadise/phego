# CPU profiles of the workload set

`go tool pprof -top -nodecount 40` for each workload of
`internal/runtime/testdata/vmbench/workloads.json`. The test binary was
cross-compiled (`GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go test -c ./internal/runtime`)
and run in the pinned linux/arm64 PHP image with
`-test.bench '^BenchmarkVMWorkloads/<name>$' -test.benchtime 3s -test.cpuprofile`.
The container ran on a shared development machine under load: read the
shares, not the times.

This directory is commit 9df66e8 (the runtime of main 3d63409, before any
stage 9 change). `../profile-9f127ce` is the same after the quickened
sequences, the ownership fast path, the remembered cycle roots and the
shorter frame pop.
