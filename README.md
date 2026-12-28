# protos

Single source of truth for all `.proto` contracts in the Duke-ECE
PolyAgent project. Generated Go code is committed under `gen/go/`, so
consumers only need `go get` — no protoc/buf setup required.

## Layout

```
proto/<package>/<version>/*.proto   # the contracts
gen/go/<package>/<version>/         # generated Go, committed — do not edit by hand
```

## Consumers (Go)

```sh
go get github.com/Duke-ECE/protos@latest   # or pin a tag, e.g. @v0.1.0
```

```go
import v1 "github.com/Duke-ECE/protos/gen/go/sandbox/v1"
```

## Adding or changing a proto

1. Edit / add files under `proto/`.
2. `buf lint` and `buf generate` (requires `buf`, `protoc-gen-go`, `protoc-gen-go-grpc`).
3. Commit both the `.proto` and the regenerated `gen/go/` — CI fails if they drift.
4. Breaking changes are rejected in CI (`buf breaking` against main). Additive
   changes (new RPCs, new fields) are fine within the same `vN` package;
   anything breaking needs a new package version (`v2`).

## Versioning

Tags follow semver: `v0.x.y` while the APIs stabilize, `v1.0.0` once they do.
Bump the patch/minor tag after merging additive changes so consumers can pin.

## Opt-in workspace lifecycle contract

`sandbox.v3.WorkspaceLifecycleService` adds durable workspace lifecycle,
whole-turn task leases, fenced tool admission and revisioned administrator
policies. It is a separate opt-in service; it does not change the legacy
`SessionSandboxService` or its checkpoint behavior. Publishing this contract
does not deploy or enable an implementation. Requirement 0009 in
`managed-agents-design` coordinates the consumers.

- Gateway derives owner/actor identity from authentication and authorizes
  session ownership, session status and administrator actions. Manager validates
  durable ownership and closed admission. Scope IDs are not authentication.
  Manager must distinguish privileged gateway calls from runtime calls; a runtime
  bearer must never authorize policy edits or fleet listing.
- Runtime acquires one bounded lease per entire turn, keeps it alive during
  model waits, and ends it on completion/failure. Beginning a task does not
  allocate compute. First tool provisions/restores or resumes lazily. Leases
  and operation fences are internal; tokens never reach the browser or logs.
- Lifecycle writes are asynchronous operations, deduplicated by request ID
  and immutable payload. Generation conflicts use `ABORTED`; a reused request
  ID with different payload uses `ALREADY_EXISTS`. Invalid input uses
  `INVALID_ARGUMENT`, unavailable ownership uses `NOT_FOUND`, unauthorized
  privileged access uses `PERMISSION_DENIED`, quotas use `RESOURCE_EXHAUSTED`,
  and closed admission/expired leases use `FAILED_PRECONDITION`. Storage or
  provider uncertainty must not be reported as successful completion.
- A normal pause has no OSS save or independent provider snapshot. Release
  succeeds only after file archive verification, durable commit and confirmed
  provider destruction. End-session closes admission before queued cleanup;
  releasing compute alone does not end a conversation. Forced deletion is not
  exposed. Consumers must not fall back to legacy destruction on a new-RPC error.
- The legacy tool/resource/ensure paths must not bypass task fencing for a
  lifecycle-managed workspace. A deployment may disable those paths in lifecycle
  mode. Read-only status/operation/policy reads must not wake compute or extend
  idle activity. A timed-out command must not be automatically replayed.
- Policy replacement and rollback require expected revision plus request ID,
  are atomically audited, and apply to new instances only. Existing-instance
  application and destructive retention activation are separate future confirmed
  workflows; reject unsupported activation instead of silently accepting it.
  Rollback validates against current safety caps and creates a new revision.
- The policy contains all 27 requirement-0009 tuning fields. Returning a field
  is not evidence that a consumer implements it. Server validates numerical and
  cross-field bounds; UI must display unavailable features honestly. No arbitrary
  provider endpoint or cloud/storage credential is exposed.

`go test ./...` checks the generated descriptors for required admission fields,
RPCs and the policy catalog. `buf breaking` remains the compatibility gate;
behavior/authorization/recovery tests belong in each implementing service.
