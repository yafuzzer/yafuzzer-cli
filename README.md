# yaf

`yaf` is the Linux command-line client for Yafuzzer. It manages
projects and runs through the yafd v1 API. Older v1 servers support the
original read commands.

## Install

Build with Go 1.22 or later from the repository root.

```sh
CGO_ENABLED=0 go build -trimpath -o yaf ./cmd/yaf
install -Dm755 yaf "$HOME/.local/bin/yaf"
yaf version --client
```

Include `$HOME/.local/bin` in your PATH. For Arch Linux, run `makepkg -si`
from a Git checkout. The root PKGBUILD uses the surrounding source tree.
Go may download dependencies on first build. OpenSSH is optional for local use.

To build both Linux archives, run `bash scripts/archive.sh` in a checkout.
With the two archives in the same directory as SHA256SUMS, verify them
with `sha256sum -c SHA256SUMS`. Extract the archive for your architecture
and install the contained `yaf` binary. Shell completion scripts are available
through `yaf completion bash`, `yaf completion zsh` and `yaf completion fish`.

## Connect

The built-in `default` context uses `unix:///run/yafd/yafd.sock`.
All context operations work offline.

```sh
yaf context create lab --host ssh://alice@lab --description "Test server"
yaf context ls
yaf context inspect lab
yaf context use lab
yaf context show
yaf health
yaf --context default ps
yaf context update lab --host ssh://alice@lab:2222/run/yafd/yafd.sock
yaf context use default
yaf context rm lab
```

SSH uses the system ssh executable, including host aliases, authentication
and host key verification. Verify the server fingerprint before first use.
The remote login runs `yafd system dial-stdio` and needs yafd in PATH
and access to its Unix socket. A URL path selects a custom remote socket.
Keep credentials in OpenSSH. Passwords in URLs are rejected. The server
can disable TCP with `listen = ""`. Treat socket access as full administrative
access even when using a read-only client.

Direct HTTP is limited to loopback, for example
`yaf -H http://127.0.0.1:8080 info`. To use an existing loopback HTTP
listener through SSH, keep `ssh -N -L 127.0.0.1:18080:127.0.0.1:8080 alice@lab`
running and use `yaf -H http://127.0.0.1:18080 info`.

Connection selection uses the first applicable entry.

1. One of `--context/-c` or `--host/-H` for this invocation.
2. `YAF_CONTEXT`.
3. `YAF_HOST`.
4. The selection saved by `context use`.
5. The built-in default.

Configuration lives in `$YAF_CONFIG`, falling back to
`$XDG_CONFIG_HOME/yafuzzer` or `~/.config/yafuzzer`. Use a private
directory (0700). Named profiles live in `contexts/*.json`. A typical
`config.json` contains the following settings.

```json
{"version":1,"currentContext":"default","output":"table","color":"auto"}
```

Choose `json` for machine output and `never` to disable color. Switch away
from an active context before removing it. The built-in default is immutable.

## Publish a project

Run `yaf init`
once in the project root to create a template, then edit `yafuzzer.toml`
by hand. The command refuses to overwrite an existing file. No later
command writes this file. Context settings are independent. New templates
use version 2. Run `yaf env profiles` to check server support. Projects
using version 1 still work with yafd 0.2.1 or later. To keep using that
format, set version to 1 and omit the environment and resources tables.

```toml
version = 2

[project]
name = "example"
sources = ["src", "include"]

[environment]
language = "auto"

[environment.dependencies]
system = ["make", "pkg-config"]

[resources]
cpu = 1
memory = "24MiB"

[targets.parser]
corpus = "corpus/parser"
dictionary = "dict/parser.dict"
limit = "30m"

[targets.decoder]
corpus = "corpus/decoder"
limit = "1h"
```

All input paths are relative to the nearest enclosing project file.
List only files and directories you intend to share, including any nested
hidden files. Git ignore rules are not consulted. The client rejects
symlinks, special files, parent traversal and absolute paths. Corpus,
dictionary and limit are optional. Limits use whole seconds up to 365 days.
Zero means unlimited.

```sh
yaf validate
yaf diff
yaf apply --dry-run
yaf apply
yaf run start parser
yaf ps
```

Validation works offline. A preview sends manifests and hashes to the
selected server to estimate missing bytes. It never sends file contents
or creates resources. Apply creates missing projects and targets by exact
name and transfers each missing SHA-256 object once. Limits are 256 MiB
per object and 2 MiB per manifest. Allow temporary disk space for one
missing object and increase the request timeout for slow connections.

Use `yaf apply parser` to publish only parser, including its copy of the
shared sources. A full apply switches all listed targets in one transaction.
Existing sessions keep their original state. A failed transfer can leave
new names and immutable inputs on the server. No selected state changes
until publication succeeds. After a revision conflict, run `yaf diff`
and review the changes before retrying. Changing a name selects a separate
identity. Removing an entry never deletes remote history.

Start uses the local project and target names to request the server's
last applied snapshot. Local changes to inputs or time limits take effect
only after apply. Other clients see the same server selection.
The server stores these inputs and runs a fixed offline control container.
It does not build or execute the uploaded files.

```sh
yaf start parser --limit 10m
yaf stop "$RUN"
yaf restart "$RUN" --reuse-corpus
yaf rm "$RUN"
```

These shortcuts also work under `yaf run`. Restart creates a new run
using the completed run's state and limit. A temporary limit changes
neither state identity nor published settings. Every run starts clean
unless --reuse-corpus is set. Only the most recently finished run within
the same project and target is eligible. A different state or deleted
parent blocks reuse, including after applying A, B and then A again.
Removal requires a completed run and confirmation. Scripts must pass
`--yes`. If a start response is lost, check `yaf ps -a` before retrying.

## One environment per project

All targets use the same environment. The three tables above are optional.
Yaf reads root manifests and declared sources without invoking any build
tools. It recognizes Go files, go.mod and go.sum, C/C++ sources and headers,
CMakeLists.txt, vcpkg.json, conanfile.txt and conan.lock. Mixed signals require
an explicit `language = "go"` or `"cpp"`. With no signals, yaf selects control.
The optional environment.version sets a minimum for Go (at least the highest
go directive found) and an exact version for other profiles. The only supported
engine is control. Language profiles describe the trusted builder. All runs
still use the same bundled inert process. Go fuzz is not enabled.

List additional system packages by name. Yafd checks them against the
offline builder catalog and records their versions. It rejects missing
packages, including cmake and libssl-dev in the current builder. No downloads,
package installation, user Dockerfiles, commands or host mounts are supported.
The default limits are 2 CPUs and 32 MiB. Allowed CPU values are 1 and 2.
Memory requests use integer MiB or GiB, minimum 16 MiB. Values above 32 MiB
are capped at 32 MiB and the preview shows both values. Enforcement depends
on Docker and host cgroups.

```sh
yaf env profiles
yaf validate
yaf env validate
yaf env diff
yaf apply
yaf env inspect
yaf env history
yaf env inspect 1
```

Only `yaf validate` works offline. Environment validation and diff require the
server and a local control image on its host. Preview sends manifest paths and
hashes, including recognized root manifests outside the source list. Apply
writes a JSON `yafuzzer.lock` beside the TOML after successful publication.
Commit the lock with the TOML. It contains the normalized request, manifest
hashes, tool and package versions, base and builder digests, local runtime
image ID and watchdog version. If server pins drift, review `yaf env diff`
and run `yaf env update` to replace the local lock, then `yaf apply` to publish.
Update alone also repairs a corrupt lock and never changes server settings.

Use a full `yaf apply` to adopt version 2, change the environment or change
resource limits. Include all previously published targets. A stale selection
or changed generation cancels the entire publication. A managed project
rejects version 1 writes. New manifest hashes, profile or dependency changes
create a revision. Other source edits, target limits, corpus files and resource
changes do not create an environment revision. `yaf start` snapshots the active
revision and resource limits. `yaf restart RUN` restores the previous snapshot
even after another publication. Reuse requires the same environment revision.
If the pinned image no longer matches the trusted tag, restore it on the server
before restarting. Use `yaf run inspect RUN` to find the stored revision.

## Read the server

```sh
yaf version
yaf info
yaf health
yaf project ls
yaf project inspect example
yaf target ls --project example
yaf state ls --project example --target demo --limit 20 --offset 0
yaf ps
yaf run ls --all --project example --target demo
yaf run ls --phase finished --limit 10 --offset 10
yaf run inspect "$RUN"
yaf run metrics "$RUN"
yaf run result "$RUN"
yaf run logs "$RUN"
yaf run watch "$RUN" --interval 2s --format json
```

Set RUN to an ID from `yaf ps -aq` or a unique prefix. Project references
accept a full ID, exact name or unique ID prefix, in that order. A target
belongs to one project. Use a project filter to distinguish identical names.
Pages default to 50 entries and allow 1 through 200. Active run listing
applies the offset after filtering. Prefix lookup can scan multiple pages.
Use full IDs for repeated queries against long histories.

| Shortcut | Command | Output |
| --- | --- | --- |
| `ps` | `run ls` | Active runs by default, all with `-a` |
| `stats RUN` | `run metrics RUN` | One watchdog snapshot |
| `logs RUN` | `run logs RUN` | Last 64 KiB at most |

Inspection combines the runtime and watchdog snapshot with a separate
result query. These reads can observe slightly different times. Missing
reports remain null in JSON. Watch emits one JSON object per line with
`--format json`. Ctrl+C ends observation and leaves the server running.
Logs are raw text by default. Use JSON for untrusted log content.

## Automation

Use `--format json` for structured output or `-q` for full identifiers on
list commands. Tables shorten identifiers to eight characters unless
`--no-trunc` is given. Use `--no-color` or NO_COLOR to disable styling.
The per-request timeout defaults to 30 seconds. Set it with `--timeout 10s`.
Diagnostics go to stderr. Server commands check API compatibility before
reading resources. Use `health` to probe liveness and readiness independently
of version negotiation.

| Exit | Meaning |
| --- | --- |
| 0 | Success |
| 1 | General error, unsupported API or failed server check |
| 2 | Invalid argument, flag or configuration |
| 3 | Connection failure or request timeout |
| 4 | Resource missing |
| 5 | Access denied |
| 6 | Conflict or ambiguous identifier |
| 7 | Server capacity exhausted |
| 130 | Interrupted |

## Development

Run `go vet ./...`, `go test ./...` and `go test -race ./...`.
The integration check `python3 test/ssh.py ./yaf` uses Python 3, OpenSSH
client and server, ephemeral keys and a synthetic local Unix server.
It does not require access to a production daemon.

To exercise publication with a disposable daemon and its cached fixture
image, run both commands with the corresponding binary paths. The first
uses HTTP and Unix. The second disables daemon TCP and uses native SSH.

```sh
python3 -B test/lifecycle.py ./yaf /path/to/yafd
python3 -B test/lifecycle.py ./yaf /path/to/yafd --ssh
```

## Linux release packages

Run `makepkg --clean` in a Git checkout to build the Arch package.
On Ubuntu 24.04 with Go, GCC, dpkg-dev and rpm installed, run
`bash packaging/linux.sh` to build DEB and RPM packages for the host.
All three formats use the local PKGBUILD installation layout.

Publishing a GitHub release with a tag matching pkgver (optional v prefix)
attaches unsigned DEB and RPM packages and per-architecture SHA-256 files
for x86_64 and arm64. Pull requests and manual package workflow runs
build test artifacts without publishing them.
