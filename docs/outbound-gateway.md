# Outbound HTTP gateway

Chopstick sends every production request to an external HTTPS service through
the local throttling gateway. The gateway is the aggregate rate-limit and
destination-allowlist boundary for all concurrently running Chopstick
processes.

The default gateway address is `http://127.0.0.1:8090`. Override it with
`CHOP_OUTBOUND_GATEWAY_URL` when the gateway is intentionally available at a
different address. There is no configuration that falls back to a direct
external connection.

Development setup generates Basic Auth credentials in
`run/outbound-gateway.env` below `CHOP_DATA_DIR`. The proxy receives the
username and a password hash. Protect the generated file because the
client password is stored there in plaintext.

For the gateway URL, username and password, the CLI checks the process
environment first, then `.env`, then the generated gateway file. Only
`CHOP_OUTBOUND_GATEWAY_URL`, `CHOP_OUTBOUND_GATEWAY_USER` and
`CHOP_OUTBOUND_GATEWAY_PASS` are taken from that file. Supply both
credentials together. Keep them out of flags, logs and shared examples.

The client and health check use the same resolved settings. Offline
commands and the viewer do not read the generated file. Yahoo sync reads
it only when the first network request is needed. Restart ingest to pick
up new credentials. Changing client settings requires no proxy rebuild.

## Policy

Chopstick owns [the gateway policy](../infra/outbound.rules).

- `sec.gov` and its subdomains share one eight-request-per-second budget.
- Yahoo Finance receives five requests per second.
- The ECB Data API receives one request per second.
- English Wikipedia receives five requests per second.
- `www.ishares.com` has a separate limit of one request per second.
- `api.openfigi.com` has a separate limit of 25 requests per minute for
  the keyless [mapping pilot](../ownership-plan.md#security-identification).
- Every other destination is rejected.

Add a destination to the policy before adding application code that contacts
it. Restart the gateway with `make gateway-start` to apply a policy change.

## Development lifecycle

The gateway source checkout defaults to:

```text
../go-proxy-app/throttling
```

Override `CHOP_GATEWAY_DIR` when the checkout is elsewhere. Manage it with:

```bash
make gateway-start
make gateway-status
make gateway-stop
make gateway-reset
```

`make gateway-reset` replaces the local credentials and rebuilds the proxy.
No gateway username or password needs to be configured manually.

`make gateway-stop` leaves the container in place. `make gateway-start`
reuses it when the policy and image tag match. A new container can use an
existing local image.

`make setup` tries to start the gateway. `chop ingest run` checks gateway
health and credentials in the background. The independent `chop-web` service can
serve local data during a gateway outage. New downloads require a working
gateway. These gateway checks use
a host denied by the allowlist and make no upstream request.

To test actual upstream requests through the gateway, pass one or more HTTPS
URLs to `chop doctor`. The command prints the HTTP status for each URL.

```bash
./bin/chop doctor \
  --upstream https://www.sec.gov/files/company_tickers.json \
  --upstream 'https://query1.finance.yahoo.com/v8/finance/chart/AAPL?range=5d&interval=1d'
```

An HTTP error can come from the gateway or the upstream. Use
`make gateway-status` to check the gateway and inspect its logs for routing
or authentication errors.

## Request path

The concrete client in `internal/platform/outbound` preserves the intended
upstream host, path, query, method, body, and headers while connecting to the
local gateway. The gateway validates the host, reserves a rate-limit slot,
and creates the HTTPS connection to the upstream service.

The client retries `429 Too Many Requests` responses with bounded exponential
backoff and jitter. It respects `Retry-After` up to the configured maximum
delay. If retries are exhausted, the final `429` response is returned to the
calling workflow.

Production callers supply gateway-backed clients to provider packages.
Tests can supply a local fixture client. SEC download code no longer
creates a client when the caller omits one.

## Verification

The `go-proxy-app` test policy uses `example.com`; automated rate-limit tests
do not generate a burst against SEC. Before running a real workflow, use
`make gateway-status` to confirm that the gateway container is healthy.
