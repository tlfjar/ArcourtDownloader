# Dependency review for PR #13

Reviewed 2026-12-11 from `main` at `8567e0222d225af4a85b5079a6d75d1140264cbd`.
The grouped PR at `0ccf563` remains unmerged. The rows below are successive
local commits. Each dependency can be reviewed separately. Apply in order
because the module files, catalog and notices overlap. No production tags,
uploads, live court requests, client documents, personal profiles or provider
calls were used. All browser and document endpoints were local fixtures.

## Acceptance matrix

| Phase and revision | Scope | Result and recommendation |
| --- | --- | --- |
| 1 · `8567e02` | Go 1.26.11, both modules at Go 1.26.0 | Tests, vet, builds and cache verification passed. Both vulnerability scans failed with four reachable findings. Hold baseline. |
| 1 · `e9a5347` | Dependabot and contributing guide | Accept separately. Both Go jobs exclude the five named paths from routine version groups. No ignore rule or security exclusion. Scheduling on GitHub remains untested. |
| 2 · `b65bd12` | Go 1.27.5 only, unchanged dependency versions | Accept compiler. Ordinary, race, Edge, workflow, package, rejection and isolated rehearsal checks passed. Three standard library findings cleared. Both scans still failed on gobwas. |
| 3 · `f3e0242` | GoAI v0.10.6 → v0.11.0, coder/websocket v1.8.15 | Accept SDK and ISC notice. Offline, build and package checks passed. Same preexisting gobwas failure on both scans. |
| 3 · `3c2e329` | chromedp v0.15.1 → v0.23.1, cdproto v0.0.0-20260321001828-e3e3800016bc → v0.160.1 | Accept together. Edge and Chrome fixtures, interruption tests with race detection, package and both scans passed. First graph with zero affecting findings. |
| 3, 5 · `41fe697` | x/sys v0.44.0 root and v0.49.0 desktop → v0.50.0 | Accept. Required native FAT32 and exFAT fixtures, Windows build, package and scans passed. |
| 4 · `0ef1a36`, `97d6511` | PDF v0.7.0 → v0.10.0, minimum Go 1.27.3, encrypted fallback test | Accept after compiler qualification. Both modules, race, native volumes, desktop, offline naming, package and scans passed. FIPS-only child test passed. |
| 6 · `e4d71d4` | Source and PE verification, tamper tests | Accept with the new module defaults. Local package and asset verification, all 34 rejection cases and isolated unsigned rehearsal passed. |

Keep existing merge checks on. The compiler and GoAI commits still need the
browser fix in their integration branch for vulnerability CI to pass. No
hosted branch, artifact, attestation or release gates were exercised here.

## Commands and coverage

Use the exact compiler first on PATH with `GOTOOLCHAIN=local`, `GOWORK=off`
and `GOFLAGS=-mod=readonly`. `go version` confirmed the compiler before
testing. The native host was Windows 11 amd64 10.0.26300, PowerShell 7.6.11,
Node 24.12.0 and Wails v2.16.0. Each dependency commit updates `go.mod` and
`go.sum` in both modules, `scripts/licenses/catalog.json` and
`THIRD_PARTY_NOTICES.txt`. Run `git show --name-only <revision>` for the
complete file list per row.

The baseline and each subsequent graph ran these checks. The ordinary check
includes `go mod verify`, `go test ./...`, vet and builds separately in each
module, plus the locked frontend tests and build. For each changed dependency
graph, `go mod tidy` and `go mod verify` in both directories and a comparison
of all four module files confirmed no further changes. Each candidate also
passed notice checks and local packaging with both production entry points.

```powershell
./scripts/check.ps1
./scripts/check-vulnerabilities.ps1 -Module root
./scripts/check-vulnerabilities.ps1 -Module desktop
```

The original [HTTP findings](https://pkg.go.dev/vuln/GO-2026-7052)
GO-2026-7052, [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) and
[GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049) affected Go 1.26.11.
[GO-2026-6940](https://pkg.go.dev/vuln/GO-2026-6940) affected gobwas/ws v1.4.0.
Final desktop `govulncheck@v1.1.4` with `-show verbose` still lists 7051 and
7052 for x/net v0.62.0 at module level only. Windows production uses
`html` and `html/atom`. Zero imported packages or called symbols were
flagged. Review x/net v0.64.0 or newer separately with its crypto/text changes.

### Compiler and dependency isolation

[Go release history](https://go.dev/doc/devel/release) and the
[Go 1.27 notes](https://go.dev/doc/go1.27) informed review of the latest
stable patch available on the review date. Go 1.27.5 passed independently,
so the Go 1.26.12 fallback was unnecessary. Upstream module directives were
checked directly against the tagged module files.

| Module | Minimum Go |
| --- | --- |
| [chromedp](https://proxy.golang.org/github.com/chromedp/chromedp/@v/v0.23.1.mod) and [cdproto](https://proxy.golang.org/github.com/chromedp/cdproto/@v/v0.160.1.mod) | 1.25 |
| [GoAI](https://proxy.golang.org/github.com/zendev-sh/goai/@v/v0.11.0.mod) and [coder/websocket](https://proxy.golang.org/github.com/coder/websocket/@v/v1.8.15.mod) | 1.25.0 and 1.23 |
| [x/sys](https://proxy.golang.org/golang.org/x/sys/@v/v0.50.0.mod) | 1.26.0 |
| PDF [v0.9.0](https://proxy.golang.org/github.com/giraffesyo/pdf/@v/v0.9.0.mod), [v0.9.1](https://proxy.golang.org/github.com/giraffesyo/pdf/@v/v0.9.1.mod) and [v0.10.0](https://proxy.golang.org/github.com/giraffesyo/pdf/@v/v0.10.0.mod) | 1.27.3 |

- Reviewed HTTP/1 response draining on close, HTTP and TLS security changes,
  and JSON v1 decoding through the new implementation. Streaming limits,
  failing TLS trust, provider response errors, manifests and receipts ran
  against fixture data. Advancing both module minimums with PDF would also
  enable certificate file/directory overrides on Windows. Both modules set
  `godebug x509sslcertoverrideplatform=0` to retain platform trust by default.
- Reviewed Windows root path and symlink normalization, I/O completion and
  cancellation, and Go build metadata. The production verifier checks the
  resulting defaults directly in both binaries.
- `check.yml` and `release.yml` pin the compiler and disable workspace
  selection. The workflow test compares pins with the catalog. The release
  preparation workflow does not install Go. The license guide records eight
  standard library sources and Unicode 17.0.0 plus uniseg's 15.0.0 data.
- A first packaging run restored absent variables as empty values on
  PowerShell 7.6. The shared environment helper now preserves absence.
  Packaging with Go 1.27.1 first on PATH and `GOTOOLCHAIN=local` selected
  exactly 1.27.5 for both PEs. PATH, GOTOOLCHAIN, GOWORK, GOOS, GOARCH,
  CGO_ENABLED, GOFLAGS and GOEXPERIMENT matched the caller after return.

### Provider, browser and PDF

`arcourt/naming_sdk_test.go` and the existing transport tests cover four
providers, schema success and malformed output, authentication configuration,
refusals, cancellation and 1 s caller / 10 s client deadlines. The SDK's
structured-output test is separate from production validation. See
[connector evaluation](ai-connector-evaluation.md).

The supplied patch was unavailable locally. The six browser runtime,
fetcher, discovery, smoke and DOM files were migrated directly from the
[tagged migration guide](https://github.com/chromedp/chromedp/blob/v0.23.1/docs/MIGRATION.md)
and allocator, action, target and remote sources. Explicit flags require
`remote.WebSocket` to avoid `ErrNoDialer`. Keep `127.0.0.1:0`, isolated
profiles, executable overrides, Edge handling, sandbox and normal TLS.
A future pipe implementation could avoid listening on a port. It would need
separate Windows handle inheritance, launch, failure and shutdown tests.

`arcourt/browser_interruption_test.go` uses a local server barrier and a
second CDP session. Queued console events arrive in order before detach.
Pending evaluations and blocked navigation complete on interruption. Late
reads return `ErrTargetDetached`. Cancellation takes precedence, with no
new retries for detach, access denial or wrong identity. Browser termination,
shutdown, profile removal, bounded startup failure and redacted diagnostics
passed. The OPAD discovery and separate HTTP download paths remain intact.

```powershell
./scripts/check.ps1 -Race
./scripts/check-fixtures.ps1
./scripts/check-fixtures.ps1 -Desktop
# In a separate session with ARCOURT_BROWSER_SMOKE=1
go test ./arcourt -run '^TestBrowserInterruptions$' -v -count=2 -timeout=150s
go test -race ./arcourt -run '^TestBrowserInterruptions$' -v -count=2 -timeout=150s
# Run once per corpus with distinct output files
foreach ($n in 3..6) {
    ./scripts/benchmark-naming.ps1 -Corpus "v$n" -ReportPath "build/replay-v$n.json"
}
```

Default Edge 158.0.4370.61 and explicitly selected Chrome 158.0.8127.108
passed browser, DOM and CLI fixtures. Edge also passed the native desktop
fixture and visible production startup, including cleanup during active work.
No owned profiles or browsers remained. Offline replay on both SDK and PDF
graphs passed. Targeted expansion labeled 43/43 readable v3 cases and 32/32
in each of v4–v6, with 16 fallbacks per corpus and zero material errors.
These are replay contract results. Live provider quality remains unmeasured.

The [PDF changelog](https://github.com/giraffesyo/pdf/blob/v0.10.0/CHANGELOG.md)
covers CJK and image decoding, JBIG2, bidirectional text and character mapping
changes through v0.9.0. v0.9.1 fixes the RC4/AES-128 panic under FIPS-only
enforcement and two-column LaTeX ordering. The latest stable v0.10.0 adds
tagged reading order. `arcourt/naming_evidence.go` sets `IgnoreStructure`
to avoid a whole-document structure walk while inspecting opening pages.
Limits remain two pages, 16 MiB input and 64 MiB cumulative reads. Evidence
and integration tests include generated text, multi-page, image-only,
encrypted, oversized and malformed PDFs. A child process enforced
`GODEBUG=fips140=only` on synthetic legacy encryption. Transport tests
cover truncation, header/trailer checks, streaming caps and writer abort or
commit. Naming failures fall back without rewriting verified PDF bytes.
SHA-256 and verified repeats passed.

### Native publication

Reviewed x/sys Windows NTSTATUS conversion, NT create/rename calls, volume
and final-path inspection, file locks, shell dialogs and credential APIs.
`arcourt/download_publish_windows.go` remains unchanged. Publication uses
a pinned directory, reparse rejection and no-replace rename. No new
filesystem, path overwrite or copy fallback was admitted.

```powershell
go test ./arcourt -run '^(TestMove|TestWindows|TestLocal)' -v -count=1 -timeout=180s
./scripts/test-windows-filesystems.ps1 -Filesystem FAT32 -Require
./scripts/test-windows-filesystems.ps1 -Filesystem exFAT -Require
go test ./arcourt -run '^(TestMove|TestLocalSymlinkDestinations|TestLocalWindows)' -v -count=1 -timeout=180s
```

The first ordinary run skipped the volume fixture and privileged symlinks.
Both initial required VHD commands failed without elevation. All four
elevated VHD runs passed, including type verification, competing writers,
collisions, interrupted staging, cancellation, repeat downloads, receipts,
first and replacement manifests, sharing failures, cleanup and recovery.
Each VHD had 47 passes and one unsupported symlink skip. Elevated NTFS had
59 passes with no skips. See [native evidence](fat-filesystem-evidence.md).
Physical media, hot removal and power loss were not tested.

### Release evidence

Compare [the license inventory](../scripts/licenses/README.md) with
`go list -deps` and `go version -m` on the extracted PEs. Both include
six shared external modules. The GUI has 23 external modules total, plus
the local root at `v0.0.0 => ..`. The replacement version is empty in
`go list` and `(devel)` in PE metadata. A first strict comparison failed on
this distinction. Verification now requires those exact representations.

- Both include coder/websocket v1.8.15 via GoAI's internal realtime transport.
  Neither includes gobwas/ws v1.4.0, httphead v0.1.0, pool v0.2.1,
  chromedp/sysutil v1.1.0 or go-json-experiment/json. The latter remains
  indirect for cdproto's older build constraints. Go 1.27 uses standard JSON v2.
- The catalog retains actual notices and hashes for MIT browser/SDK code,
  Coder ISC, x/sys BSD-3-Clause, PDF Apache-2.0 and Adobe terms. Five BSD
  CJK files belong to both PEs. The Core 14 terms use LicenseRef-Adobe-Core14.
  Module checksums, embedded file hashes and license material are checked
  during generation. The four application frontend assets remain GUI only.
- `scripts/release-tool/main.go` and `scripts/test-release-packaging.ps1`
  enforce the compiler, executable roles, source stamps and revision,
  Windows amd64 v1, disabled cgo, trimpath, production tags, TLS default,
  module inventories and sums. Wails omits Go VCS stamping and uses the
  linker identity and Windows resources. See [release checks](releasing.md).

```powershell
./scripts/generate-notices.ps1 -Check
./scripts/test-build-info.ps1
./scripts/test-release-workflow.ps1
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 -shellcheck= -pyflakes=
./scripts/package-windows.ps1
# Use the package command's printed development directory for $assets
./scripts/verify-release-assets.ps1 -AssetsPath $assets -Tag development -Local
./scripts/test-release-packaging.ps1 -AssetsPath $assets
./scripts/test-tagged-unsigned-release.ps1
```

Local checks passed, including SPDX 2.3 schema, internal/external SBOM
identity, ZIP entries, inner and outer hashes, unsigned PE checks, tamper
rejection and exact build-to-archive handoff. Rehearsals used disposable
repositories only. Windows PowerShell 5.1 initially blocked local scripts.
The build identity suite passed under process-scoped RemoteSigned and
PowerShell 7. Actionlint ran without optional ShellCheck or pyflakes plugins.
Arch Linux on WSL with Go 1.27.5 also passed `go mod verify` in each module,
root `go test ./...`, `go vet ./...`, `go build ./...` and desktop
`go test ./internal/app` and vet, including both test suites with `-race`.
Linux results do not establish Windows compatibility.

## Rollback

Use `git revert <revision>` on the relevant row in reverse integration order.
The Dependabot change stands alone. For a full rollback, remove the FIPS
test and PE policy before reverting PDF and its two module defaults. Revert
x/sys to the previous split versions, browser to the prior protocol pair, or
GoAI to remove Coder as needed. Reconcile both module files and notices for
any partial revert and repeat the checks for the resulting graph. Repeat the
native fixtures after Windows, compiler or publication changes. Never roll
back by replacing existing downloads or receipts. Reverting the browser
reintroduces the gobwas finding. Reverting the compiler requires reverting
PDF first and qualifying a patched alternative such as 1.26.12. Keep such
rollbacks out of releases until the full gates pass again.
