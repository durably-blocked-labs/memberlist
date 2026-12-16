# ResetNodes retention control

Upstream: https://github.com/hashicorp/memberlist/pull/106

- Pre-fix source: `83f00a8febb8f13daa2beaf61340cb0ecaf47ec7`.
- Post-fix source: `23ad4b7d7b38496cd64c241dfd4c60b7794c254a`.
- Branches: `lab/control-106-pre` and `lab/control-106-post`.
- Upstream test: `TestMemberList_ResetNodes`; its post-fix assertions are carried to both builds.
- Adapter test: `TestPsearch/ResetNodesRetention`; plain adapter check: `TestLabRegression`.

Three members are registered locally and test2 is marked dead. Reset must retain
three members and test2's map entry within the 100 ms gossip-to-dead interval.
After 200 ms, reset must leave two members and remove that entry.

This is a local state/time control, not a message-schedule workload. The adapter
uses the upstream operations and assertions with an in-memory Memberlist instead
of opening unused sockets. The upstream test binds localhost on an ephemeral port
and shuts down afterward for portability. Local shuffling is incidental to the
assertion. No orchestrator-visible messages exist; distributed scheduling slots
remain open.

## Build and run

Use the sealed Bubbles Go toolchain at commit
`fac5102e5a9d45527e46485b0b2b580d0c17d5f8` and a clean synctest checkout at
`7f6d76049e8239432fd15f2afdb0edb674e25083`, beside this checkout as
`../memberlist-synctest`. The CLI rewrites the module replacement in its export.

```sh
export GOROOT=/path/to/sealed/toolchain
export GOTOOLCHAIN=local GOFLAGS=-p=4
export GODEBUG=asyncpreemptoff=1 BUBBLES_FIXED_HASHKEY=1
"$GOROOT/bin/go" mod download
"$GOROOT/bin/go" vet .
"$GOROOT/bin/go" test -count=1 -timeout=30s -run '^(TestLabRegression|TestMemberList_ResetNodes)$' .
```

The pre-fix tests should fail at `Bad length`; post-fix tests should pass.
TestPsearch reports assertion failures in `status.json`; its process exit status
alone does not indicate whether the regression was detected.

The historical source predates modules. Added go.mod/go.sum pin lab dependencies
identically within the pair; these are not claimed to reconstruct its original
dependency environment. Unrelated legacy tests receive vet compatibility fixes:
goroutine Fatalf becomes Errorf plus return, a malformed Println becomes Printf,
and a TCP address uses JoinHostPort. Production Go files remain at their pins.
