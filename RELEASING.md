# Release branches and module identity

| Repository | Platform v1 | Legacy v0 | Go module |
| --- | --- | --- | --- |
| viant/xdatly | main | master | github.com/viant/xdatly |
| viant/datly | main | master | github.com/viant/datly |

The [last legacy SDK commit before the rename](https://github.com/viant/xdatly/commit/88fc13248650758c8db460fa2ac4bb22ef3de8c4)
is available on `master`. Legacy consumers should retain their root and nested
module pins. The platform SDK on `main` uses a single module. Datly depends on
the SDK, which must remain independent of the runtime.

## Existing xdatly clones

The old `main` is now `master`, and the old `v1` is now `main`. Check
`git branch -vv` and `git worktree list` before pulling. Preserve local commits
and avoid merging the two lines. If you have both branches, migrate the legacy
checkout first. Resolve any existing destination name before renaming.

In a legacy checkout with the old `main` checked out, run

```sh
git branch -m main master
git fetch origin master
git branch --set-upstream-to=origin/master master
```

In a platform checkout with the old `v1` checked out, run

```sh
git branch -m v1 main
git fetch origin main
git branch --set-upstream-to=origin/main main
git remote set-head origin -a
```

Fresh clones use `main` automatically. Update scripts that explicitly fetch
`v1` or expect the legacy SDK at `main`.

## Publication order

1. Run the [SDK checks](CONTRIBUTING.md), including the dependency boundary test.
2. Publish the reviewed SDK revision on `main`. Resolve its Go module version
   by commit and pin that version when updating Datly on `main`.
3. Run Datly regression and generated-component checks with the published SDK.
   Keep local workspace overrides and development replacements out of releases.
4. Create a new version tag only after release qualification. Branch changes
   do not publish a Go release.
