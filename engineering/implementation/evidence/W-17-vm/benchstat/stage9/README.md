# W-17 stage 9 measurements

The runs behind the "階段九" section of `engineering/decisions/W-17-vm.md`.
Every directory holds the files the "Runtime layout benchmarks" workflow
uploaded, unchanged; `*.system.txt` names the runner's CPU and the commit.

| Directory | What | Workflow run |
|---|---|---|
| `baseline-9df66e8` | Phego against PHP 8.5.12 before any change (the runtime of main 3d63409) | 46275202752 |
| `1-quickened-3d63409-1dde03e` | before and after the quickened sequences | 46276851433 |
| `2-owned-1dde03e-ef6ad85` | before and after the ownership fast path | 46276860396 |
| `3-rooted-ef6ad85-fd735be` | before and after the remembered cycle roots | 46276870572 |
| `4-pop-fd735be-9f127ce` | before and after the shorter frame pop | 46276880092 |
| `after-four-5dd50e4` | Phego against PHP after the four changes, before the review fixes | 46276880092 |
| `final-2fdfa4c` | Phego against PHP and PHP with the JIT, and main 3d63409 against 2fdfa4c | 46279112539 |
| `profile-baseline-9df66e8`, `profile-9f127ce` | CPU profiles per workload, see the README inside the first | local, pinned linux/arm64 image |

`workloads-vs-php-<arch>.table.md` is the table to read: per element, with
the empty workload subtracted from each side. The `.benchstat.txt` beside it
compares the raw lines. `stage9-pair-<arch>.benchstat.txt` compares two
commits; the `fused` rows of BenchmarkVMDispatch in directories 1 to 4 ran
the quickened program, not the fused candidate, and are not used (fixed in
289260b).
