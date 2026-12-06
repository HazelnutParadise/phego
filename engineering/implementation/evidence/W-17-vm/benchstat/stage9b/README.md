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
| `20-float-d27ca59-7c121dc` | main against 7c121dc (float operations written out in runFast after the integer path) | 47464944120 |
| `21-float-e1217ea-7c121dc` | e1217ea against 7c121dc alone | 47464955100 |
| `22-operands-d27ca59-6cb7c11` | main against 6cb7c11 (operand pointers kept to the general path); reverted | 47467102900 |
| `23-operands-7c121dc-6cb7c11` | 7c121dc against 6cb7c11 alone | 47467109942 |
| `24-lean-d27ca59-c54f34d` | main against c54f34d (array, Store and foreach operations behind fastOther) | 47469884930 |
| `25-align-d27ca59-7ffcff4-a`, `-b` | main against 7ffcff4 (loop padded back to a 64-byte boundary), two runs; reverted | 47472195947, 47472205370 |
| `26-align-c54f34d-7ffcff4` | c54f34d against 7ffcff4: the 32 bytes alone | 47472214949 |
| `27-sameloop-d27ca59-90216bd-a`, `-b` | main against 90216bd (the loop's code identical to main's), two runs; reverted | 47474350605, 47474357692 |
| `28-sameloop-c54f34d-90216bd` | c54f34d against 90216bd alone | 47474365128 |
| `29-shift-d27ca59-607e162-a`, `-b`, `-c` | main against 607e162 (branch codex/w17-layout-probe): main with only the loop moved to batch three's addresses, three runs | 47476481047, 47476489020, 47476496050 |
| `30-perloop-d27ca59-15f2d8e` | main against 15f2d8e (entry checks per cycle) | 47481474787 |
| `31-perloop-13e63fa-15f2d8e` | 13e63fa against 15f2d8e alone | 47481480770 |
| `32-all-d27ca59-feaae3b` | main against feaae3b (entry checks in one pass) | 47483469410 |
| `33-nofloat-d27ca59-b6db8f5-a`, `-b` | main against b6db8f5 (branch codex/w17-float-probe: chain floats through numericBinary only), two runs | 47485499886, 47485517447 |
| `34-nofloat-feaae3b-b6db8f5` | feaae3b against b6db8f5 alone | 47485508465 |
| `35-mainpath-d27ca59-e1a65d6-a`, `-b` | main against e1a65d6 (branch codex/w17-float-probe2: main's general path, no written-out floats), two runs | 47487336672, 47487354124 |
| `36-mainpath-feaae3b-e1a65d6` | feaae3b against e1a65d6 alone | 47487345202 |
| `37-floatout-d27ca59-6c4de4b-a`, `-b` | main against 6c4de4b (branch codex/w17-float-probe3: main's general path with float + - * < <= written out, the code adopted as aa7a520), two runs, and Phego against PHP | 47489128578, 47489143757 |
| `38-floatout-e1a65d6-6c4de4b` | e1a65d6 against 6c4de4b alone | 47489135991 |
| `39-leaf-efaaeec-0b7610c` | batch four: main against the leaf calls with a scratch window | 47519796564 |
| `40-noscratch-0b7610c-c9f90f0` | the scratch window against operands resolved when the Program is built | 47521601245 |
| `41-noscratch-efaaeec-c9f90f0` | main against c9f90f0 | 47521611550 |
| `42-tailfields-efaaeec-dc3f1d3` | main against the leaf fields moved to the end of vmFunction | 47523698059 |
| `43-tailfields-c9f90f0-dc3f1d3` | c9f90f0 against dc3f1d3 alone | 47523708951 |
| `44-progleaves-efaaeec-bfa2fa8` | main against the leaf data kept in Program | 47525929110 |
| `45-leafpos-efaaeec-8229fc6` | main against the layout probe: main with push, runFast and the loop at bfa2fa8's addresses | 47526170377 |
| `46-leafpos-8229fc6-bfa2fa8` | the layout probe against bfa2fa8: the leaf calls with the position held equal | 47526179724 |
| `47-fastother-efaaeec-4e8ba50-a` | main against the adopted head (fCall after fastOther's switch), first run | 47528395934 |
| `48-fastother-efaaeec-4e8ba50-b` | the same, second run | 47528407991 |
| `49-refused-efaaeec-b794109` | main against fCalls a run turns off after a streak of refusals, declining every entry of their cycle; adds BenchmarkVMLeafCalls | 47533387746 |
| `50-quickcall-efaaeec-043cef7` | main against the off state tested in fastCall and the quickened call run after the chain leaves at an fCall | 47536243450 |
| `51-sometimes-efaaeec-2cfe7b7` | the same with BenchmarkVMLeafCalls/sometimes keeping its chain (the merged head) | 47538315385 |
| `52-intfn-2ec31fe-d8f0a84` | batch five: main against integer call trees run without frames (runInt), first version | 47604558389 |
| `53-intscratch-2ec31fe-28169dc` | main against runInt fused, its first stack in the run's scratch and every guard tested | 47608730785 |
| `54-review-2ec31fe-d379c84` | main against the review fixes (refused-work budget, worklist analysis); the merged head | 47612001563 |
| `55-closure-2380052-60a38fb` | batch six: main against leaf closure calls in the fast path (first version, named leaf body split) | 47620150138 |
| `56-method-2380052-040c7c3` | main against leaf method calls, `$c->n` in the fast path and the named leaf body as on main | 47627456590 |
| `57-chainoff-2380052-0b3eba5-a` | main against cycles a run turns off and runs from its own unchained copy; adds BenchmarkVMChainRefusals; first run | 47634808818 |
| `58-chainoff-2380052-0b3eba5-b` | the same, second run | 47637503017 |
| `59-framecode-2380052-84799e3-a` | main against the frame keeping its code in a new field, first run | 47641021434 |
| `60-framecode-2380052-84799e3-b` | the same, second run | 47641028466 |
| `61-runslot-2380052-a2316b1-a` | main against the frame's run code held in the slot of its plain code (the merged head), first run, and Phego against PHP | 47666643141 |
| `62-runslot-2380052-a2316b1-b` | the same, second run | 47666653026 |

`workloads-vs-php-<arch>.table.md` is the table to read. Its target column
is 0.2 times PHP's time per element. "Go native" and "ideal interpreter"
come from `workloads-vs-php-<arch>.floor.txt`: the workload written
directly in Go, and hand-compiled for an interpreter that only dispatches.
