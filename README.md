# yaf

`yaf` is the Linux command-line client for Yafuzzer. Version 0.1.0 reads
the yafd v1 API. Context changes are local. All server requests use GET.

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
| 130 | Interrupted |

## Development

Run `go vet ./...`, `go test ./...` and `go test -race ./...`.
The integration check `python3 test/ssh.py ./yaf` uses Python 3, OpenSSH
client and server, ephemeral keys and a synthetic local Unix server.
It does not require access to a production daemon.
