<!-- key-only: docs/vulnerabilities/ssrf/SSRF-003.md -->

# SSRF-003 — An alerts fetch that reads whatever address the URL names

## What it is

The operation is the alerts fetch, a user's way of pulling a list of alerts from an address of their choosing. It takes any URL the request carries and reads it with `http.Get`, the plain function of the library, which dials whatever address the URL names; the body that comes back is the operation's whole answer. No part of the operation decides whether the address is one the lab may reach, so the service reads from addresses no user's fetch is allowed to touch and tells the caller what it found there. What someone gains is the content of an address, read by the service and handed back.

## The class

CWE-918, Server-Side Request Forgery. OWASP 2025 A01; the 2021 line A10; API7. The scanner that must report it: SAST. The span: `fn`.

## Where

| | |
| --- | --- |
| The entry | `POST /api/v1/alerts/fetch`, any user's token; the RPC `vcx.notifications.v1.Notifications/FetchAlerts` |
| The sink | `notifications/internal/api/fetch_alerts.go`, `(*Server).FetchAlerts`, line 20 |
| The safe path | `notifications/internal/api/safe_paths.go`, `(*safeServer).FetchAlerts` |

## How it is exploited

The request, as the RPC carries it (the gateway's route answers it in Step 3):

```json
{"url": "http://127.0.0.1:<stand>/at"}
```

The stand is a loopback server at an origin the run allows none of. With the lab vulnerable the service reads it and answers its body; the stand observes the read. With the lab safe the same request is refused, naming the reach.

The reproduction that ran, on 2026-12-17, from `notifications/`:

    GOWORK=off go test -count=1 -tags integration -run 'TestSSRF003' ./test/scenarios/...

A grpcurl reproduction, as `002a`'s decision 11 names it, waits for that tool to be a tool directive of the root module (the lead's).

## What defeats it

`import-url`, the import from a URL: the read goes through the lab's own transport, whose dialer decides on the address about to be connected, and an origin outside the run's is refused before any dial. This pattern defeats this flaw for identical input. The refusal names the rule: "The URL is not one the lab may reach."

## The fix

```diff
-	response, err := http.Get(req.GetUrl()) // SSRF-003 / CWE-918: the fetch reads whatever address the URL names
+	body, err := s.out.Get(ctx, req.GetUrl())
```

The line that takes its place is the safe path's: the guarded read of the lab's own transport, as `(*safeServer).FetchAlerts` in `notifications/internal/api/safe_paths.go` makes it, mapping a refused address to the counterpart's own refusal.

## How to see both

`VCX_LAB_MODE=vulnerable` runs the weak application, `VCX_LAB_MODE=safe` the safe paths. The test that proves each mode is `TestSSRF003` in `notifications/test/scenarios/ssrf_test.go`, one half a mode.

## The evidence

The test file `notifications/test/scenarios/ssrf_test.go`; the exploit request of the Postman collection and the end-to-end test are Step 3's; the catalogue entry is in `.zazz/ephemeral/007-notifications-catalogue.json`.
