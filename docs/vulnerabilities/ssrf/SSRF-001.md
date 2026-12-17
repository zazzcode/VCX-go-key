<!-- key-only: docs/vulnerabilities/ssrf/SSRF-001.md -->

# SSRF-001 — A webhook test that sends wherever the URL leads

## What it is

The operation is `testWebhook(url)`, a user's way of trying a webhook address before committing to it. It takes any URL the caller writes and sends a signed delivery to it through the package's plain HTTP client, the default one, which dials whatever the URL names and follows where it leads. Nothing in the operation's own path decides whether the address is one the lab may reach: the URL travels from the request to the client as it stands, and a caller can point it at an address no webhook delivery is allowed to touch. What someone gains is a request, made by the service itself, to an address of their choosing — here, observed by a stand the run allows nothing of.

## The class

CWE-918, Server-Side Request Forgery. OWASP 2025 A01; the 2021 line A10; API7. The scanner that must report it: SAST. The span: `svc`.

## Where

| | |
| --- | --- |
| The entry | `testWebhook(url)`, any user's token; the RPC `vcx.notifications.v1.Notifications/TestWebhook` |
| The sink | `notifications/internal/delivery/client.go`, `(*Client).Post`, line 79 |
| The caller of the sink | `notifications/internal/api/test_webhook.go`, `(*Server).TestWebhook` and its `sendSample` |
| The safe path | `notifications/internal/api/safe_paths.go`, `(*safeServer).TestWebhook` |

## How it is exploited

The request, as the RPC carries it (the gateway's route `POST /api/v1/webhooks/test` answers it in Step 3):

```json
{"url": "http://127.0.0.1:<stand>/webhook/alice"}
```

The stand is a second loopback server at an origin the run allows none of: not the receiver named by `NOTIFICATIONS_RECEIVER`. With the lab vulnerable the service dials it and the delivery is observed there, body and `X-VCX-Signature` together, and the operation answers `DELIVERED`.

The reproduction that ran, on 2026-12-17, from `notifications/`:

    GOWORK=off go test -count=1 -tags integration -run 'TestSSRF001' ./test/scenarios/...

Both halves pass: the vulnerable half asserts the stand observed one delivery; the safe half asserts the same request is refused. A grpcurl reproduction, `go tool grpcurl` with a harness certificate as `002a`'s decision 11 names it, waits for that tool to be a tool directive of the root module (the lead's); recorded for this run by the test's own command.

## What defeats it

`previewWebhook`, and the safe path of `testWebhook` itself: the send goes through the lab's own transport, whose dialer decides on the address about to be connected — an origin outside the run's is refused before any dial. This pattern defeats this flaw for identical input. `setWebhookUrl` refuses the same URL when it is saved — the origin is not the receiver's — and `registerWebhook` refuses it by verifying the URL with one guarded delivery of its own; both name their rule.

## The fix

```diff
-	return c.post(ctx, http.DefaultClient, url, body, secret) // SSRF-001 / CWE-918: the plain client sends the delivery wherever the URL leads
+	return c.post(ctx, c.http, url, body, secret)
```

The line that takes its place is the safe path's: the client's own transport, the lab's guarded one. The whole safe path is `(*safeServer).TestWebhook` in `notifications/internal/api/safe_paths.go`, which counts the attempt and sends through the guarded client, as `previewWebhook` does.

## How to see both

The key runs as its variable says: `VCX_LAB_MODE=vulnerable` for the weak application, `VCX_LAB_MODE=safe` for the safe paths. The test that proves each mode is `TestSSRF001` in `notifications/test/scenarios/ssrf_test.go`, one half a mode.

## The evidence

The test file `notifications/test/scenarios/ssrf_test.go`; the exploit request of the Postman collection and the end-to-end test are Step 3's; the catalogue entry is in `.zazz/ephemeral/007-notifications-catalogue.json`.
