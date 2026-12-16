# failedRemote error-classification control

Upstream: https://github.com/hashicorp/memberlist/pull/242

- Pre-fix source: `619135cdd9e5dda8c12f8ceef39bdade4f5899b6`.
- Post-fix source: `7e2219b23f3331101f56694b69a09c76b9707f7b`.
- Branches: `lab/control-242-pre` and `lab/control-242-post`.
- Upstream test: `TestMemberlist_FailedRemote`; its post-fix cases are carried to both builds.
- Adapter test: `TestPsearch/FailedRemoteClassification`; plain adapter check: `TestLabRegression`.

The upstream error table requires UDP writes to count as remote failures and UDP
reads not to count. Both builds use the same table and expected booleans.
The adapter replaces nested testing subtests with a loop and labels failures by
case name; it does not change expected results.

This is a deterministic local error-classification control, not a network fault
or message-schedule workload. It does not establish suspicion transitions,
network-unreachable handling end-to-end, or membership convergence. No
orchestrator-visible messages exist; distributed scheduling slots remain open.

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
"$GOROOT/bin/go" test -count=1 -timeout=30s -run '^(TestLabRegression|TestMemberlist_FailedRemote)$' .
```

Pre-fix should fail on UDP write (`expected true, got false`); post-fix should pass.
TestPsearch records assertion outcomes in status.json independently of process exit.

Lab compatibility changes are identical within the pair: Go 1.27, synctest
dependency, x/net v0.10.0, x/sys v0.15.0 and x/crypto v0.17.0 (the older socket
package fails to link against current Go), and legacy goroutine Fatalf calls
changed to Errorf plus return for mandatory CLI vet.
Production Go files remain at their source pins.
