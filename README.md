# yaf

Linux client for yafd 0.3. Build with `go build ./cmd/yaf`. Run
`go test -race ./...` and `go vet ./...` before submitting changes.
The nested command syntax replaces the 0.2 commands.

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

Pull reads HEAD only. Missing settings are merged. Resolve conflicts with
--ours or --theirs, or use --overwrite for replacement. Restore creates a
new HEAD from an existing revision and replaces local settings. Both preserve
the local context. TOML formatting and comments may change. Source files are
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
