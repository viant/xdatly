# Migrating to the v1 SDK

The platform v1 SDK on `main` introduces new public contracts. It keeps the canonical module
path `github.com/viant/xdatly`, but replaces the previous nested-module layout
with one module. It is not a drop-in update for every previous handler or session.
Keep existing applications on their current pinned versions until migrated.

## Coordinate module versions

Use the SDK version pinned in the target Datly revision’s `go.mod`.
For development against the SDK tip, `go get github.com/viant/xdatly@main`
resolves the branch to a concrete version. Verify compatibility before committing
the pin. See [RELEASING.md](RELEASING.md) for local branch migration instructions.

Remove obsolete requirements on separately versioned SDK submodules after updating
imports, then run `go mod tidy` and the application's tests. Do not keep old and
new module providers for the same import path: they can cause ambiguous imports.

## Update application contracts

| Previous package area | v1 package area |
| --- | --- |
| `handler/async` | `async` |
| `handler/auth` | `auth` |
| `handler/exec` | `exec` |
| `handler/response` | `response` |
| `handler/state` | `state` |
| `handler/tracing` | `tracing` |
| `handler/logger` | `logger` |
| `handler/mbus` | `mbus` |
| `handler/differ` | `differ` |

These are responsibility mappings, not promises of identical types or signatures.
Review each contract at the new package. The old `types/core`, `types/custom` and
`extension` nested modules are not part of this SDK.

Implement `handler.Contract[I, O]` for typed handlers. The reduced session exposes
`Binder()` and `Response()`. Request scoped `DML`, `Sequencer`, `Flusher` or `Data`
capabilities instead of depending on the previous broad session surface. Runtime
implementations and component discovery belong to Datly.

Preserve transaction semantics when migrating: queued DML is not a confirmed
commit, and flushing a caller-owned transaction does not transfer commit ownership.
Use completion outcomes for messages that depend on a successful commit.

## Verify the migrated application

Compile the application against the matched SDK/runtime revisions. Exercise real
input binding, handler execution, output/error handling and transaction completion.
For exposed components, verify HTTP/MCP behavior as well as compilation. Check
initialization/finalization hooks, sparse inputs, null values and any async replay
or message publication the application uses.

## Optional invoker lifecycle arguments

The existing `handler.Initializer`, `handler.Finalizer`, and
`handler.ErrorFinalizer` names and method signatures remain unchanged. Their
source declarations now live in `handler/initializer.go` and
`handler/finalizer.go`; imports stay `github.com/viant/xdatly/handler`.
`InjectorFinalizer`, MCP hooks, and `component_invoker` field injection remain
supported. Existing application hooks do not require migration.

New input/output scaffolds use the independent `InvokerInitializer` and
`InvokerFinalizer` interfaces. When adopting them, remove the invoker field only
if no other application method uses it. Input `Init(ctx, invoker)` runs before
execution. Output `Finalize(ctx, invoker)` composes children before transaction
completion; it is not a timing-equivalent replacement for post-completion
`Finalize(ctx)`. Keep commit-dependent publication in the outcome callback.
Go cannot overload methods: choose one Init signature per input type and one
Finalize signature per output type. Regeneration preserves existing authored
lifecycle files.

## Shared Binder interface

`handler.Binder` now embeds `github.com/viant/bindly.Binder` and retains its existing
`Lookup` method. `binder.Bind(ctx, target)` calls remain valid. The shared Bind method
accepts `...bindly.BindOption`; implementations and test doubles must include that
variadic parameter. Explicitly typed method values must use the variadic function
type or a two-argument closure. This is a source change for implementers, not a
change to ordinary call syntax.

Invocation adapters still own source and scope semantics. Datly's ordinary binder
defaults to the canonical input and forwards explicit options. Specialized scoped
and SQL-view binders preserve their existing admission rules and reject unsupported
options rather than silently dropping them. Bindly remains the execution engine.
