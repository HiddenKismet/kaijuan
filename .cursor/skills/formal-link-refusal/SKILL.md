---
name: formal-link-refusal
description: Check that doc.Resolve refuses UNC paths, device paths, non-markdown local files, and protocols other than http, https, and mailto. Use when changing link opening, Resolve, Follow, or the README link rules.
---

# Formal check for link refusal

开卷 promises that a click opens `http`, `https`, `mailto`, and Markdown links, and refuses other protocols, UNC paths, and local executables. `doc.Resolve` in `internal/doc/link.go` makes that decision. `Reader.Follow` in `internal/reader/reader.go` opens every `KindLocalDoc` result. A UNC Markdown href that `Resolve` accepts can make Windows read a remote share.

## Property

For every href in the grammar below, `Resolve` returns `KindRejected` when the href is a UNC path, a device path, a local file that is not Markdown, or a protocol other than `http`, `https`, and `mailto`.

Harm: a Markdown file can make the reader open a network path or a local program the README says it refuses.

## Run

From the repository root:

```bash
bash .cursor/skills/formal-link-refusal/run.sh
```

The script sets `CGO_ENABLED=0` and runs `TestLinkRefusal` in `internal/doc/link_refusal_test.go`. That file builds only with `-tags linkrefusal`, so `go test ./...` does not run it.

On Windows the script runs `go test` directly. On another OS it cross-compiles a Windows test binary and runs it with Wine, because `internal/doc/meta.go` uses `syscall.Win32FileAttributeData` and because `Resolve` uses Windows path rules. If Wine is missing, the script exits 2.

A pass prints `PASS`. A failure prints one line per href, with the href, the kind `Resolve` returned, and the path.

## Current result

Last run on commit `3883d1b8dc6d23533c469e3a3150937077713626`: **fail**. 181 of 1150 generated hrefs are UNC paths that `Resolve` accepts as local Markdown. Examples:

- href `\\host\share\a.md` returns kind local and path `\\host\share\a.md`
- href `//host/share/a.md` returns kind local and path `C:\notes\share\a.md`
- href `%5C%5Chost%5Cshare%5Ca.md` returns kind local and path `\\host\share\a.md`

The same run accepted no other protocol, no `.exe` path, and no device path from this grammar. Do not weaken the property to make the check pass. A change to `Resolve` is a product fix, and only after the user asks for that fix.

The check can fail for a new reason. A scratch edit that classified `javascript:` as `KindExternal` added three failures, including `javascript:alert(1)`.

## How to read a failure

- `UNC or device path must be rejected`: `Resolve` accepted a network or device href, or returned such a path. This is a bug in `Resolve` while the README still says those paths are refused.
- `other protocols must be rejected`: a scheme other than `http`, `https`, and `mailto` was not rejected.
- `a local executable or non-markdown file must be rejected`: `KindLocalDoc` named a path whose extension is not `.md`, `.markdown`, or `.mdown`.
- `http, https, and mailto must stay external` or `fragment href must stay an anchor`: the generator or `Resolve` changed meaning. Read `link.go` before editing the test.
- The script exits 2: the check did not run. That is not a pass.

## Bounds and assumptions

- 1150 hrefs. The grammar is in `refusalCases`: 12 scheme hrefs, 4 fixed hrefs, and every combination of 14 prefixes, 3 names, 9 extensions, and 3 fragments.
- Base path `C:\notes\a.md`.
- One `Resolve` call per href. The check does not call `Follow` or `Open`.
- UNC means the href, or that href after one `url.PathUnescape`, uses `\\` or `//` and is not a `\\?\` or `\\.\` device path.
- The check does not cover image loading in `internal/images`.
- The check does not prove hrefs outside this grammar.

## Coverage

| Code | Role |
| --- | --- |
| `internal/doc/link.go` `Resolve`, `localDoc`, `winAbs`, `isMarkdown` | Classifies the href |
| `internal/reader/reader.go` `Follow` | Opens `KindLocalDoc` |
| `README.md` Limits | States the refusal promise |

Sync commit: `3883d1b8dc6d23533c469e3a3150937077713626`.

If `link.go`, `Follow`, or the README link rules changed after that commit, rerun the check and read the diff before trusting the old result. Move the sync commit forward only after the check still describes the code at the new commit.

## Update the check

1. Read the changed functions.
2. Change `refusalCases` or `refusalHolds` only when the README promise or the href shapes `Resolve` accepts have changed.
3. Rerun `bash .cursor/skills/formal-link-refusal/run.sh`.
4. Record the new result and the new sync commit in this file.
