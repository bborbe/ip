---
status: completed
approved: "2026-12-24T12:50:12Z"
generating: "2026-12-24T13:01:29Z"
prompted: "2026-12-24T13:06:40Z"
verifying: "2026-12-24T13:16:47Z"
completed: "2026-12-24T13:16:55Z"
branch: dark-factory/return-only-valid-client-ip
task: 07cfb41e-144b-5ee6-bf42-64aed5abb8ea
---

## Summary

- `GET /` is meant to answer with the caller's IP address.
- Today it answers with whatever text a forwarding header contains, even when that is not an IP address.
- After this change a header value counts only if it is a valid IPv4 or IPv6 address; otherwise the next source is used.
- The order of the sources and the answer for valid values stay the same, except that surrounding whitespace is now always removed.

## Problem

Proxies may write `unknown` or an empty entry into `X-Forwarded-For`, and any client can send free text in the three supported headers. The service then answers `200` with a body such as `unknown`, although it knows the real connection address. A script that stores the body as an IP address stores garbage.

## Goal

The body of `GET /` is a valid IP address whenever the connection address or one of the headers holds one. Header text that is not an IP address never reaches the body.

## Non-goals

- No list of trusted proxies. A client can still send a false but valid address.
- No search through later entries of `X-Forwarded-For`. Only the first entry is looked at, as today.
- No support for header values with a port (`203.0.113.7:4711`, `[2001:db8::1]:4711`). They are not plain addresses, so they are skipped.
- No support for IPv6 zones (`fe80::1%eth0`) in header values; they are skipped. The connection address keeps its zone, as today.
- No rewriting of a valid address into another notation.
- No new HTTP status, endpoint, flag, metric or log line.

## Acceptance Criteria

All handler checks are test cases in `pkg/handler/ip_test.go` that call `ServeHTTP` through `NewIPHandler()` and compare the complete response body. AC1 is the table test `TestIPHandler_InvalidHeader`, AC2 the table test `TestIPHandler_ValidHeader`, with one subtest per row. `RemoteAddr` is `192.0.2.1:1234` unless a row says otherwise.

- [ ] AC1: header text that is not an address is skipped. Evidence: `go test -mod=mod -v -run 'TestIPHandler_InvalidHeader$' ./pkg/handler/...` exits 0 and prints seven subtest `--- PASS` lines, one per row:
  - `X-Forwarded-For: unknown` → `192.0.2.1`
  - `X-Forwarded-For: unknown` and `X-Real-IP: 198.51.100.7` → `198.51.100.7`
  - `X-Forwarded-For: , 70.41.3.18` → `192.0.2.1`
  - `X-Forwarded-For: 203.0.113.7:4711` → `192.0.2.1`
  - `X-Forwarded-For: fe80::1%free text` → `192.0.2.1`
  - `X-Real-IP: not-an-ip` and `X-Remote-Addr: 198.51.100.8` → `198.51.100.8`
  - `X-Remote-Addr: not-an-ip` → `192.0.2.1`
- [ ] AC2: valid values are returned, without surrounding whitespace. Evidence: `go test -mod=mod -v -run 'TestIPHandler_ValidHeader$' ./pkg/handler/...` exits 0 and prints five subtest `--- PASS` lines, one per row:
  - `X-Forwarded-For: 2001:db8::1, 70.41.3.18` → `2001:db8::1`
  - `X-Forwarded-For` set to ` 203.0.113.195 ` (one space on each side) → `203.0.113.195`
  - `X-Real-IP` set to ` 198.51.100.7 ` (one space on each side) → `198.51.100.7`
  - `X-Remote-Addr: 198.51.100.9` → `198.51.100.9`
  - `RemoteAddr` `192.0.2.5` (no port), no headers → `192.0.2.5`
- [ ] AC3: the three existing tests `TestIPHandler_XForwardedFor`, `TestIPHandler_XRealIP` and `TestIPHandler_RemoteAddr` still exist and pass, with unchanged request headers and expected bodies (`203.0.113.195`, `192.168.1.1`, `192.0.2.1`). Evidence: `go test -mod=mod -v -run 'TestIPHandler_(XForwardedFor|XRealIP|RemoteAddr)$' ./pkg/handler/...` prints three `--- PASS` lines for them.
- [ ] AC4: the README says that header values which are not valid IP addresses are skipped, and its feature list names `X-Remote-Addr`. Evidence: `grep -n 'valid IP' README.md` prints at least one line, and the `Returns client IP from` line contains `X-Remote-Addr`.
- [ ] AC5: `CHANGELOG.md` has a `## Unreleased` section above `## v2.3.7` with one `fix:` entry for this change. Evidence: `grep '^## ' CHANGELOG.md | head -1` prints `## Unreleased`, and `grep -A3 '^## Unreleased' CHANGELOG.md` prints a `- fix:` line.
- [ ] AC6: Ginkgo and Gomega stay indirect. Evidence: `grep -E 'onsi/(ginkgo|gomega)' go.mod` prints only lines ending in `// indirect`.
- [ ] AC7: `make precommit` exits 0.

## Verification

```bash
go test -mod=mod ./pkg/handler/...
make precommit
```

## Desired Behavior

1. The sources are checked in the same order as today: first entry of `X-Forwarded-For`, `X-Real-IP`, `X-Remote-Addr`, connection address.
2. Surrounding whitespace of a header value is removed before it is checked and returned.
3. A header value that is a valid IPv4 or IPv6 address without a zone is returned as written.
4. Any other header value is ignored and the next source is checked.
5. The connection address is handled exactly as today: host part, or the full value when it has no port.

## Constraints

- `NewIPHandler()` and the type `IPHandler` keep their signatures.
- Status `200`, the `Content-Type` header, the metric `ip_requests_total` and the existing log line do not change.
- Only the standard library is used for the address check. `go.mod` gets no new requirement.
- New tests follow the existing file: plain `testing` with `httptest`. This wins over the Ginkgo line in `docs/dod.md`, because Ginkgo would become a direct requirement for one small test file. Every prompt generated from this spec repeats this exception.
- Files under `.github/` are not edited.

## Failure Modes

| Trigger | Expected behavior | Recovery |
|---|---|---|
| Header holds text that is not an address | The next source is used, status 200 | None needed |
| All three headers hold invalid text | The connection address is returned | None needed |
| Header holds a very long value | It is not a valid address, so it is skipped and not part of the body | None needed |

## Security / Abuse

Header values come from the client. After this change free text can no longer be reflected into the body. A forged but valid address is still possible, see Non-goals.

## Do-Nothing Option

Callers keep getting text such as `unknown` as an IP address with status 200 and must check every answer themselves.
