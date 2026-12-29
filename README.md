# yaf

Linux client with a development profile for yafd 0.5. The 0.4 and 0.3 profiles remain available for CI. Build with `go build ./cmd/yaf`. Run
`go test -race ./...` and `go vet ./...` before submitting changes.
The nested command syntax replaces the 0.2 commands.

## Build metadata

`yaf --version` prints only `yaf <version>`. A local build defaults to `dev`.
The internal `version.Info()` map also includes the platform and the full
Git revision stamped by Go, with `-dirty` for a modified checkout. A build
without Git metadata (including `-buildvcs=false`) reports `unknown` for the
commit unless supplied at link time. No Git command runs at startup.

Packaging passes the package version and source revision via `-ldflags -X`.
Each override is independent. The Arch recipe, DEB/RPM staging and archive
script use the same revision lookup at the project root.

## Connections

```sh
yaf --version
yaf context create lab ssh://anton@server
yaf context checkout lab
yaf context
yaf context status
```

Use a private Unix socket or SSH to a trusted host. Keep HTTP on loopback.
Settings live in the user configuration directory under yafuzzer. YAF_CONFIG
can point to an absolute directory. Switch away before `yaf context rm lab`.
A local optional section selects a connection for the project.

```toml
[context]
name = "lab"
endpoint = "ssh://anton@server"
```

Checkout leaves TOML intact. A different effective context produces a warning
on stderr. Check the destination before confirming registration on apply.
A conflicting endpoint is rejected. Contexts are excluded from revisions.

## Project history

```sh
yaf init
# Edit yafuzzer.toml and select only non-sensitive files.
yaf validate
yaf apply --dry-run
yaf apply -m 'Initial configuration'
yaf project ls
yaf project example status
yaf project example history
yaf project example diff r1
yaf project example diff r1 r2
yaf project example status r1
yaf project example pull --dry-run
yaf project example restore r1
```

Apply publishes all targets together. With changes and no message, a terminal
opens YAF_EDITOR, VISUAL, EDITOR or vi. Scripts must pass -m. Version 2 uses
one environment per project and pins it in yafuzzer.lock. The offline control
only runs the bundled inert binary. Uploaded inputs never execute.

Pull reads HEAD only. Local-only targets require an explicit choice.
Use --ours to retain local settings and merge missing fields, --theirs
to match the server selection, or --overwrite for replacement. Unchanged
merges preserve the original bytes. Changed merges can move comments.
If TOML cannot be parsed, check the selected user context before running
pull --overwrite. Recovery saves a private .yafuzzer.toml.broken-* backup.
When the project connection cannot be read, listing and recovery use the
current user connection with a warning. Apply still rejects invalid TOML. Restore creates a
new HEAD from an existing revision and replaces local settings. Both preserve
a readable local context. Source files are
never restored. Review the next dry run before publishing again.

## Sessions

```sh
yaf projects
yaf project example targets
yaf project example target left start
yaf ps --format json
yaf project example target left history
yaf p example t left status
yaf p example t left status a12b34cd
yaf p example t left log -f a12b34cd
yaf p example t left stop
yaf p example t left report a12b34cd
```

Replace the example ID with a unique prefix within the target. Stop without
an ID requires exactly one active run. A stopped run can have an absent
report. Use `ps -a` for past sessions and `targets -a` for removed targets.
Omit a target from the next publication to retire it. To delete a run use
`yaf p example t left rm ID`. To delete the project use `yaf p example rm`.
Confirm interactively or supply -y. Project deletion leaves local files intact.

Use --limit and --offset for lists, --no-trunc for full IDs, --format json
for scripts and --help for syntax. Generate shell integration with
`yaf completion bash`. Remote completion queries the selected server without
a persistent cache. For a disposable daemon with the control image installed,
run `python3 -B test/lifecycle.py ./yaf /path/to/yafd`.

### Waiting sessions

`yaf ps` lists queued and running sessions. The STATUS column uses the
daemon's session status and falls back to phase on older servers. A queued
session has no start time or running duration. Check `yaf system status`
for server-wide counts and limits. Use `yaf project example target left stop`
to cancel a pending session. The cancelled entry remains in `yaf ps -a`.
A duplicate request returns code 6 and the existing session ID. A full
queue returns code 7. A new revision does not release a busy target.

## Export completed sessions

```sh
yaf project example target left export a12b34cd
yaf p example t left export a12b34cd --format json -o results.tar.gz
yaf p example t left export a12b34cd --report --format table -o report.txt
yaf p example t left export a12b34cd --report --format json -o - | jq .
yaf p example t left export a12b34cd --logs --artifacts
```

The default archive contains manifest.json with SHA-256 values, the report,
the run revision's configuration where available, and retained files under
logs/, corpus/ and artifacts/. Sources, local connection settings and Docker
credentials are excluded. Select any combination of --report, --logs,
--corpus and --artifacts. A standalone report is plain TXT or JSON. All
other selections produce tar.gz. Names default to PROJECT-TARGET-ID plus
the extension. Only finished runs qualify. Manual stops and failed starts
are excluded. An explicit --report requires a complete result. Full export can recover
the remaining files, with a warning and report_status in manifest.json.

Use -y to replace a regular file. Disk output is published only after
the SHA-256 trailer is verified. For stdout, discard partial streams on
a nonzero exit. Proxies must preserve HTTP trailers. For exports --timeout measures inactivity during transfer. The output format applies to the report, including inside
archives. Text has no terminal colors. JSON retains full IDs and original
counters. Average speed is executions divided by active seconds, undefined
at zero duration. Progress uses recorded events and the first observed
sample where available. Average RSS is the arithmetic mean of samples.

### Project actions

Use `yaf project example log` for the action list and `yaf project example log 42` for one action. Numbers are local to the project. Revision history includes successful revisions only. Action logs require a server advertising actions v1. The client polls short requests during apply and restore. A disconnected client leaves the accepted action running. Ctrl+C requests cancellation while waiting. After reconnecting, run `yaf project example log` to find the action number,
then `yaf project example cancel 42` to stop a queued or running action.
Use a positive action number, without the revision prefix `r`. Cancelling
an already cancelled action is safe. Completed revisions remain intact.
Progress and the command for reading the log go to stderr unless `-q` is set.

Use `yaf apply --verbose` for progress on stderr. A missing lock can be recovered by pull even when TOML is unchanged. Review conflicts with `pull --dry-run` before using `--theirs` to replace local values.

Use `yaf system status` for Docker and server status, or `yaf system df` for source, artifact and journal sizes in bytes. Administrative cleanup runs locally on the daemon host.

### Local dependency updates (develop)

Commit `yafuzzer.lock` with the version 2 TOML. Use `yaf update --dry-run` to
compare the current lock with the daemon's inventory, then `yaf update` to
write the local file. Only `apply` publishes a revision. The mutually exclusive
`--packages` and `--base` options refuse changes outside that scope. A missing
lock falls back to the current server revision. Review unexpected changes
before updating. Unknown lock schemas are rejected.

A daemon provisioned with the trusted Debian 13 control supports e.g.

```toml
[environment.dependencies]
repositories = ["debian"]
apt = ["make", "ca-certificates"]
```

Omit repositories to use the available inventory. An empty list excludes all
sources. Exact requests such as `make=4.4.1-2` must match the installed version.
The offline preview checks installed packages only. It cannot install new
packages, resolve custom archives or change the runtime of an existing run.

### Debian runtime on yafd 0.4

For a server configured with the Debian base, use a version 2 project
and the fixed control profile. The server owns the repository URLs, public
keys and priorities. The client can select names only.

```toml
[environment]
language = "control"
[environment.dependencies]
apt = ["file", "make"]
repositories = ["debian"]
```

Omit repositories for all approved sources. Use an empty list to forbid
package downloads. Review `yaf apply --dry-run` before `yaf apply -m "Pin dependencies"`.
Commit the resulting JSON lock. Version 3 records the base platform digest,
architecture and package closure. Base packages inherit integrity from the
base image. A local validation base uses its Docker ID and cannot be silently
converted into a registry release.

Use `yaf update --packages` to retain the base or `yaf update --base` to
retain the packages. Plain `yaf update` refreshes both. All three support
`--dry-run`. A successful update changes only the local lock. Applying unchanged
inputs can repair a missing prepared image without publishing a revision.
For slow repositories set a longer per-request timeout, e.g. `yaf --timeout 5m apply`.
Use `yaf project NAME pull` to recover the current lock and configuration.
Restoring a revision leaves local source files untouched.

## Make projects (0.5 development)

`yaf init` writes the version 3 template. Keep one root Makefile and
list it explicitly in the sources. Write a target named `all` that places
an executable for each declared target in `out/`. A minimal project uses

```toml
version = 3
[project]
name = "sample"
sources = ["Makefile", "src"]
[build]
system = "make"
[environment]
engine = "libfuzzer"
[environment.dependencies]
apt = []
[targets.demo]
```

Run `yaf validate`, then `yaf apply -m first` with a build-capable daemon.
The engine determines C/C++. Each target uses the same build and dependencies.
The example expects `out/demo`. The output may contain supporting files and
relative links that resolve inside the output tree. A failed build leaves
the previous revision and local lock in place.

Review an output mismatch in the project log. Only after reviewing the new
checksums use `yaf project sample restore r1 -y --accept-rebuild`. The
ordinary overwrite confirmation alone cannot accept a changed build.
Use `--verbose` on apply or restore to stream action output on stderr.
Unchanged applies verify the cached output without adding a revision.
This stage verifies compilation and packaging. Target execution remains disabled.
