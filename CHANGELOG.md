# Changelog

## 0.3.3

Show server diagnostics, support quoted editor arguments without a shell, fit tables to terminal width, and handle overlapping live log windows. Identical windows remain indistinguishable without server offsets.

## 0.3.2

- Preserve comments on pull, flag local-only targets and recover damaged TOML with a backup.
- Stage lock updates before restore and detect concurrent local edits.
- Label synthetic results and recover available files when a full export lacks a valid report.
- Apply export timeout to inactivity and clarify runtime errors.

## 0.3.1

- Export completed sessions as checked tar.gz archives or separate TXT and JSON reports.
- Show average execution speed, recorded progress and resource statistics.

## 0.3.0

- Replace flat commands with scoped project, target and context operations.
- Publish project revisions and environment locks, compare, pull and restore configuration.

## 0.2.1 (unreleased)

- Initialize a project once and validate manually maintained TOML offline.
- Preview changes, transfer missing content and publish targets atomically.
- Start published states, override one run, stop, restart and remove runs.
- Support temporary OpenSSH integration tests and capacity exit code 7.

## 0.1.0

- Manage local contexts and connect over Unix sockets, loopback HTTP or SSH.
- Read server health, projects, targets, states, runs, metrics, results and logs.
- Follow a run with watch and consume JSON snapshots in pipelines.
- Build for Linux amd64 and arm64 or install from an Arch Linux checkout.
