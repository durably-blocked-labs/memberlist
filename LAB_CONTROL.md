# Graceful-leave reaping control

Upstream: https://github.com/hashicorp/memberlist/pull/254
Report: https://github.com/hashicorp/memberlist/issues/253

- Pre-fix source: `5f7e38462a63af8e5a908ebd8dc7f4ca36226204`.
- Post-fix source: `0bff30975d0b772ab5fe6bfe689c79cc6b1650f1`.
- Branches: `lab/control-254-pre` and `lab/control-254-post`.
- Upstream test: `TestMoveDeadNodes`; its post-fix cases/assertions are carried to both builds.
- Adapter test: `TestPsearch/GracefulLeaveReaping`; plain adapter check: `TestLabRegression`.

The upstream nine-entry fixture mixes alive/dead/left states aged 10 or 20 seconds.
With a 15-second interval the partition index must be five, retaining the recent
dead and left entries at indices two and three. All other retained entries must
be alive; the removable suffix must contain only dead or left entries.

This deterministic local state/time control does not perform a graceful leave
over a transport or prove eventual push/pull exhaustion. The adapter preserves
the upstream states, ages, ordering, and predicates. No orchestrator-visible
messages exist; distributed scheduling slots remain open.

## Build and run

Use sealed Bubbles Go `fac5102e5a9d45527e46485b0b2b580d0c17d5f8`
and clean synctest `7f6d76049e8239432fd15f2afdb0edb674e25083`
beside this checkout as `../memberlist-synctest`.
The CLI rewrites the replacement in its export.

```sh
export GOROOT=/path/to/sealed/toolchain
export GOTOOLCHAIN=local GOFLAGS=-p=4
export GODEBUG=asyncpreemptoff=1 BUBBLES_FIXED_HASHKEY=1
"$GOROOT/bin/go" mod download
"$GOROOT/bin/go" vet .
"$GOROOT/bin/go" test -count=1 -timeout=30s -run '^(TestLabRegression|TestMoveDeadNodes)$' .
```

Pre-fix should fail at `bad index`; post-fix should pass.
TestPsearch records assertion outcomes in status.json independently of process exit.

Lab dependency changes are identical within the pair: Go 1.27, synctest,
x/net v0.10.0, x/sys v0.15.0 and x/crypto v0.17.0. The historical socket package
does not link against current Go. Production Go files remain at their pins.
