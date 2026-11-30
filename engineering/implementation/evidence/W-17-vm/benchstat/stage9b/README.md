# W-17 stage 9B measurements

The runs behind the "階段九 B" section of `engineering/decisions/W-17-vm.md`.
Every directory holds the files the "Runtime layout benchmarks" workflow
uploaded, unchanged; `*.system.txt` names the runner's CPU and the commit.

| Directory | What | Workflow run |
|---|---|---|
| `floor-4707bf0` | Phego against PHP 8.5.12 before any change of the stage, with the 0.2x target and the two floors of `BenchmarkVMWorkloadFloor` | 46384606371 |

`workloads-vs-php-<arch>.table.md` is the table to read. Its target column
is 0.2 times PHP's time per element. "Go native" and "ideal interpreter"
come from `workloads-vs-php-<arch>.floor.txt`: the workload written
directly in Go, and hand-compiled for an interpreter that only dispatches.
