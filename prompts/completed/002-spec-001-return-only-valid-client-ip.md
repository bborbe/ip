---
status: completed
spec: [001-return-only-valid-client-ip]
summary: Validated header IPs in the handler (skipping invalid values), added table-driven tests, updated README and CHANGELOG, and make precommit passes.
execution_id: 07cfb41e-144b-5ee6-bf42-64aed5abb8ea-exec-002-spec-001-return-only-valid-client-ip
dark-factory-version: dev
created: "2026-12-24T14:05:00Z"
queued: "2026-12-24T13:14:42Z"
started: "2026-12-24T13:14:45Z"
completed: "2026-12-24T13:16:47Z"
branch: dark-factory/return-only-valid-client-ip
task: 07cfb41e-144b-5ee6-bf42-64aed5abb8ea
---

<summary>
- The IP endpoint only ever answers with a valid IPv4 or IPv6 address
- Header text such as "unknown" or free text is ignored and the next source is tried
- Header values are trimmed of surrounding spaces before being checked and returned
- Header values that are not plain addresses (with a port or an IPv6 zone) are skipped
- Valid IPv4 and IPv6 header values are returned exactly as written
- The connection address fallback behaves exactly as before
- New table-driven tests cover the skipped and accepted header cases
- The README explains that invalid header values are skipped and lists the legacy header
- The changelog records the fix under an Unreleased section
- Existing tests, status code, response headers, metric and log line are unchanged
</summary>

<objective>
Make the handler behind `GET /` return only valid IPv4 or IPv6 addresses: header values that are not plain addresses are skipped in favour of the next source, so free text from a client or proxy can no longer reach the response body. The check must use the standard library only, and the existing source order and connection-address fallback must stay the same.
</objective>

<context>
Read `CLAUDE.md` for project conventions and build commands.
Read `docs/dod.md` for the Definition of Done — note the test-framework exception stated in the constraints below overrides its Ginkgo line.
Read `pkg/handler/ip.go` — `IPHandler`, `NewIPHandler`, `ServeHTTP` and the unexported `getClientIP(r *http.Request) string` helper.
Read `pkg/handler/ip_test.go` — existing plain-`testing` tests `TestIPHandler_XForwardedFor`, `TestIPHandler_XRealIP`, `TestIPHandler_RemoteAddr`.
Read `README.md` and `CHANGELOG.md` before editing them.
Read `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` for general Go test conventions (the plain-`testing` style of `pkg/handler/ip_test.go` wins over its Ginkgo advice here).
</context>

<requirements>
1. In `pkg/handler/ip.go`, change `getClientIP(r *http.Request) string` so that each of the three headers is trimmed and validated before it is returned. Use only the standard library (`strings` and `net` are already imported; `net/netip` may be used instead of `net.ParseIP`). Do not add any new module requirement to `go.mod`.

2. Validation contract for a header value:
   - Trim surrounding whitespace with `strings.TrimSpace` first.
   - The trimmed value is accepted only if it is a valid IPv4 or IPv6 address **without** an IPv6 zone. `net.ParseIP` satisfies this directly (it returns `nil` for zones). If you use `netip.ParseAddr`, you MUST also reject `addr.Zone() != ""`.
   - Values with a port (`203.0.113.7:4711`, `[2001:db8::1]:4711`), with a zone (`fe80::1%eth0`, `fe80::1%free text`), empty or whitespace-only values, and arbitrary text (`unknown`, `not-an-ip`, very long strings) are all rejected.
   - The accepted value is returned as its trimmed text, not rewritten into another notation.
   - Add a small unexported helper for this check (for example `validIP(value string) (string, bool)`); the tests must not call unexported helpers — they go through `NewIPHandler()` and `ServeHTTP` only.

3. Source order in `getClientIP` stays exactly as today, each source falling through when its value is not accepted:
   - `X-Forwarded-For`: split at the first `,` (if present), take only the first entry, trim it, validate it. If it is not accepted, continue to the next source — do NOT look at later comma-separated entries. If the header is present but the first entry is empty (for example `, 70.41.3.18`), the entry is rejected and the next source is used.
   - `X-Real-IP`: trim and validate; if not accepted, continue.
   - `X-Remote-Addr`: trim and validate; if not accepted, continue.
   - Connection address `r.RemoteAddr`: handled exactly as today — `net.SplitHostPort` and return the host part, or the full `r.RemoteAddr` when `SplitHostPort` returns an error. Do NOT validate or trim `r.RemoteAddr`; its zone and its no-port full value are kept as today.

4. Keep `IPHandler`, `NewIPHandler() *IPHandler`, and `ServeHTTP(w http.ResponseWriter, r *http.Request)` signatures unchanged. Status `200`, the `Content-Type` header, the `ip_requests_total` metric, the existing `glog.V(2)` log line and the `#nosec G705` comment stay as they are. No new HTTP status, endpoint, flag, metric or log line.

5. Add two table-driven tests to `pkg/handler/ip_test.go`, using plain `testing` with `httptest` (NOT Ginkgo/Gomega), each row a `t.Run` subtest that builds a request with `httptest.NewRequest(http.MethodGet, "/", nil)`, calls `handler.NewIPHandler().ServeHTTP(rec, req)`, asserts `rec.Code == http.StatusOK`, and compares the complete response body `rec.Body.String()` with the expected value. `httptest.NewRequest` sets `RemoteAddr` to `192.0.2.1:1234` by default; set `req.RemoteAddr` explicitly only for rows that need a different value. Keep subtest names free of `/` characters.

   Test `TestIPHandler_InvalidHeader` — exactly these seven rows:
   - `X-Forwarded-For: unknown` → body `192.0.2.1`
   - `X-Forwarded-For: unknown` and `X-Real-IP: 198.51.100.7` → body `198.51.100.7`
   - `X-Forwarded-For: , 70.41.3.18` → body `192.0.2.1`
   - `X-Forwarded-For: 203.0.113.7:4711` → body `192.0.2.1`
   - `X-Forwarded-For: fe80::1%free text` → body `192.0.2.1`
   - `X-Real-IP: not-an-ip` and `X-Remote-Addr: 198.51.100.8` → body `198.51.100.8`
   - `X-Remote-Addr: not-an-ip` → body `192.0.2.1`

   Test `TestIPHandler_ValidHeader` — exactly these five rows:
   - `X-Forwarded-For: 2001:db8::1, 70.41.3.18` → body `2001:db8::1`
   - `X-Forwarded-For` set to `" 203.0.113.195 "` (one space on each side) → body `203.0.113.195`
   - `X-Real-IP` set to `" 198.51.100.7 "` (one space on each side) → body `198.51.100.7`
   - `X-Remote-Addr: 198.51.100.9` → body `198.51.100.9`
   - `RemoteAddr` set to `192.0.2.5` (no port), no headers → body `192.0.2.5`

   Cover the long-header failure mode in a separate plain-`testing` function `TestIPHandler_LongInvalidHeader`: one request with `X-Forwarded-For` set to a very long non-IP value (for example `strings.Repeat("unknown", 2000)`), asserting status 200 and body `192.0.2.1`. `TestIPHandler_InvalidHeader` keeps exactly the seven subtests above.

   Do not modify the existing tests `TestIPHandler_XForwardedFor`, `TestIPHandler_XRealIP`, `TestIPHandler_RemoteAddr`; their request headers and expected bodies (`203.0.113.195`, `192.168.1.1`, `192.0.2.1`) stay unchanged.

6. Update `README.md`:
   - In the Features list, change the `Returns client IP from ...` bullet so it names `X-Forwarded-For`, `X-Real-IP`, `X-Remote-Addr`, or `RemoteAddr` (the line must contain `X-Remote-Addr`).
   - Under `### GET /` / the `Headers checked (in order):` list, add a sentence stating that header values that are not valid IP addresses are skipped and the next source is checked (the README must contain the literal phrase `valid IP`).

7. Update `CHANGELOG.md`: insert a new section at the top of the changelog content, directly above `## v2.3.7` and after the SemVer preamble bullets:

   ```markdown
   ## Unreleased

   - fix: skip header values that are not valid IP addresses
   ```

   Leave the existing `## v2.3.7` and all older sections unchanged. The `## Unreleased` heading must be the first `^## ` line in the file and must contain one `- fix:` entry.

8. Do not add Ginkgo or Gomega to `go.mod`; they must stay indirect (`// indirect` lines). Do not edit anything under `.github/`.

9. Self-check before finishing: re-run every command in `<verification>` and confirm each result, then walk acceptance criteria AC1–AC7 from the spec against the change.
</requirements>

<constraints>
- `NewIPHandler()` and the type `IPHandler` keep their signatures.
- Status `200`, the `Content-Type` header, the metric `ip_requests_total` and the existing log line do not change.
- Only the standard library is used for the address check. `go.mod` gets no new requirement.
- New tests follow the existing file: plain `testing` with `httptest`. This wins over the Ginkgo line in `docs/dod.md`, because Ginkgo would become a direct requirement for one small test file. Every prompt generated from this spec repeats this exception.
- Files under `.github/` are not edited.
- Non-goals (do not implement): no list of trusted proxies; no search through later entries of `X-Forwarded-For` (first entry only); no support for header values with a port (`203.0.113.7:4711`, `[2001:db8::1]:4711`) — they are skipped; no support for IPv6 zones (`fe80::1%eth0`) in header values — they are skipped, while the connection address keeps its zone as today; no rewriting of a valid address into another notation; no new HTTP status, endpoint, flag, metric or log line.
- Header values come from the client: after this change free text can no longer be reflected into the body.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
</constraints>

<verification>
Run each command and confirm its stated outcome:

```bash
set -o pipefail
go test -mod=mod -v -run '^TestIPHandler_InvalidHeader$' ./pkg/handler/... | tee /tmp/invalid.log
go test -mod=mod -v -run '^TestIPHandler_ValidHeader$' ./pkg/handler/... | tee /tmp/valid.log
go test -mod=mod -v -run '^TestIPHandler_(XForwardedFor|XRealIP|RemoteAddr)$' ./pkg/handler/... | tee /tmp/existing.log
grep -c -- '--- PASS: TestIPHandler_InvalidHeader/' /tmp/invalid.log   # must print 7
grep -c -- '--- PASS: TestIPHandler_ValidHeader/' /tmp/valid.log       # must print 5
grep -c -- '--- PASS: TestIPHandler_' /tmp/existing.log                # must print 3
grep -n 'valid IP' README.md                                           # at least one line
grep 'Returns client IP from' README.md | grep -q 'X-Remote-Addr'
test "$(grep '^## ' CHANGELOG.md | head -1)" = '## Unreleased'
awk '/^## /{sec=$0} sec=="## Unreleased" && /^- fix:/{found=1} END{exit !found}' CHANGELOG.md
! grep -E 'onsi/(ginkgo|gomega)' go.mod | grep -vq '// indirect'
make precommit
```

`make precommit` must exit 0. All three `go test` commands must exit 0.
</verification>
