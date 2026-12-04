# W-17 stage 9B measurements

The runs behind the "階段九 B" section of `engineering/decisions/W-17-vm.md`.
Every directory holds the files the "Runtime layout benchmarks" workflow
uploaded, unchanged; `*.system.txt` names the runner's CPU and the commit.

| Directory | What | Workflow run |
|---|---|---|
| `floor-4707bf0` | Phego against PHP 8.5.12 before any change of the stage, with the 0.2x target and the two floors of `BenchmarkVMWorkloadFloor` | 46384606371 |
| `1-scratch-4707bf0-82ba8de` | before and after the pooled per-run scratch | 46386559547 |
| `2-float-82ba8de-c2e7a83` | before and after the float sequences, and Phego against PHP at c2e7a83 | 46386573786 |
| `3-all-6fb439b-6c9e906` | main 6fb439b against 6c9e906, and Phego against PHP at 6c9e906 | 46390161912 |
| `4-chain-6c9e906-5d760fa` | before and after the fast chain, and Phego against PHP at 5d760fa | 46396286150 |
| `5-all-6fb439b-6d97199` | main 6fb439b against 6d97199 (chain entered in loops only, call and array changes), and Phego against PHP at 6d97199 | 46399811121 |
| `6-all-6fb439b-f932135` | main 6fb439b against f932135 (after the second review's changes), and Phego against PHP at f932135 | 46403404174 |
| `7-all-6fb439b-6e6ac71` | main against 6e6ac71 (chain entered only on a cycle of the chain) | 46413377462 |
| `8-all-6fb439b-e4fde08` | main against e4fde08 (the cycle detection follows a constant Branch's other edge) | 46416058547 |
| `9-default-e4fde08-b862aa9` | the stage 9B opcodes dispatched from the switch's default case: slower, reverted | 46417293933 |
| `10-all-6fb439b-6b535d3` | main against 6b535d3 (no window field on the frame), and Phego against PHP at 6b535d3 | 46421867974 |
| `11-ret-cc3626d-2f12728` | batch two: main cc3626d against retSimple alone | 47375798946 |
| `12-all-cc3626d-b2bb4e2` | main against b2bb4e2 (retSimple, join slots, $this properties) | 47377432217 |
| `13-all-cc3626d-d6deaff` | main against d6deaff (the loop's own code as before batch two), and Phego against PHP at d6deaff | 47381808543 |
| `14-loopsize-b2bb4e2-d6deaff` | b2bb4e2 against d6deaff alone | 47386422123 |
| `15-all-cc3626d-60083c5` | main against 60083c5, and Phego against PHP at 60083c5 | 47386405691 |
| `16-cold-d27ca59-e746cae` | batch three: rare instructions moved out of the loop's switch; slower, reverted | 47395480785 |
| `17-arrays-d27ca59-aee950c` | main against aee950c (element reads and writes in the chain) | 47399747978 |
| `18-all-d27ca59-8e070a6` | main against 8e070a6 (keyed reads, Store and foreach in the chain) | 47401502239 |
| `19-all-d27ca59-1a6f402` | main against 1a6f402 (foreach decline in the loop), and Phego against PHP at 1a6f402 | 47405790736 |

`workloads-vs-php-<arch>.table.md` is the table to read. Its target column
is 0.2 times PHP's time per element. "Go native" and "ideal interpreter"
come from `workloads-vs-php-<arch>.floor.txt`: the workload written
directly in Go, and hand-compiled for an interpreter that only dispatches.
