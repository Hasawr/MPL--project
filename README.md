# Message passing vs shared memory in Go: concurrency bugs

Course: Modern Programming Languages Technologies, topic 02

Group: İsmixan Qasımov, Həsən Məmmədov, Sahil Qulizadə

## Question

Go encourages channels over shared memory. Does that remove concurrency bugs, and do Go's own tools catch the bugs that remain?

Main source: Tu, Liu, Song, Zhang, *Understanding Real-World Concurrency Bugs in Go*, ASPLOS 2019.

## The programs

| Folder | Style | Bug |
|---|---|---|
| `b01_mutex` | shared memory | a goroutine waits for a lock it already holds |
| `b02_channel` | message passing | a worker sends after the receiver has left |
| `b03_counter` | shared memory | a counter is changed without a lock |
| `b04_withdraw` | shared memory | the check and the change are two separate steps |
| `b05_close` | message passing | a channel is closed twice |
| `b06_loopvar` | shared memory | goroutines share one loop variable (Go 1.21 rules) |

`lab` is a helper for the first two bugs. `runall` runs every test. `check` is a setup test.

`b04_withdraw` and `b05_close` contain a 1 ms pause that makes a rare bug visible.

## How to run

Needs Go 1.27 or newer. The race detector also needs a C compiler (on Windows, a recent mingw-w64 gcc).

    go run ./runall
    go run ./b01_mutex buggy solo
    go run ./b02_channel buggy service
    go run -race ./b03_counter buggy

Replace `buggy` with `fixed` to run the corrected version.

## Results

Wrong results in 100 normal runs, buggy versions:

| Bug | Codespaces (Linux, 2 CPUs, Go 1.27.5) | PC (Windows, 12 CPUs, Go 1.27.0) |
|---|---|---|
| `b03_counter` | 29 | 100 |
| `b04_withdraw` | 100 | 100 |
| `b05_close` | 100 | 100 |
| `b06_loopvar` | 100 | 99 |

Every fixed version gave 0 wrong results on both machines.

- Race detector (Codespaces only, 100 runs each): reported `b03` and `b06` in every run, and `b04` and `b05` in none.
- Deadlock detector: reported `b01` only when nothing else was running. It never reported `b02`.
- Goroutine leak profile (new in Go 1.27): found both `b01` and `b02` in service mode.

Raw output is in `results-codespaces` and `results-windows`.

## AI assistance

The code and this README were written with the help of Claude (Anthropic). The group ran the experiments on its own machines. The chat history is available on request.
