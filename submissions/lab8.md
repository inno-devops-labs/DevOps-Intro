# Lab 8 — SRE and Monitoring

## Task 1


![Grafana dashboard](lab8-dashboard.jpg)

### Design questions

**a)** Prometheus must be able to reach QuickNotes' `/metrics` endpoint. QuickNotes does not initiate a connection to Prometheus. If the target is unreachable, Prometheus marks it `DOWN` and cannot collect new samples.

**b)** A 5-second interval increases scrape traffic, storage, and query load and can make short-window rate queries noisy. A 5-minute interval gives poor time resolution, can hide short incidents, and delays alert evaluation.

**c)** `rate()` is appropriate for the Traffic panel because it gives a smoothed per-second rate from a counter and handles counter resets. `irate()` uses only the latest two samples and is noisier; `delta()` measures change over time and is not the right normalized counter rate.

**d)** File provisioning makes dashboards and data sources reproducible, reviewable, and automatically available after a fresh stack start.

## Task 2

Rule: `monitoring/prometheus/alerts.yml`. Runbook: `docs/runbook/high-error-rate.md`.

```yaml
- alert: QuickNotesHighErrorRate
  expr: |
    (
      sum(rate(quicknotes_http_responses_by_code_total{code=~"4..|5.."}[1m]))
      / sum(rate(quicknotes_http_requests_total[1m]))
    ) > 0.05
    and
    (
      sum(rate(quicknotes_http_responses_by_code_total{code=~"4..|5.."}[5m]))
      / sum(rate(quicknotes_http_requests_total[5m]))
    ) > 0.05
  for: 5m
  labels:
    severity: page
  annotations:
    summary: QuickNotes error ratio is above 5%
    runbook: docs/runbook/high-error-rate.md
```

The alert was observed in `FIRING` state after sustained malformed requests.

![Firing alert](lab8-alert-firing.jpg)

### Runbook

#### What this alert means

More than 5% of QuickNotes requests returned 4xx or 5xx responses in both the last minute and last five minutes, continuously for five minutes.

#### Triage steps

1. Check `http://localhost:19090/targets`; confirm the `quicknotes` target is `UP`.
2. Check `http://localhost:18082/health` and inspect `docker compose logs --since=10m quicknotes` for startup, persistence, or request errors.
3. Compare `quicknotes_http_responses_by_code_total` by `code` with `quicknotes_http_requests_total`; identify whether errors are 4xx client requests or 5xx service failures.
4. Check the latest deployment or configuration change and verify whether `/notes` and `/metrics` respond normally.

#### Mitigations

- Roll back the most recent QuickNotes image or configuration change.
- Restart QuickNotes with `docker compose restart quicknotes`; preserve the `quicknotes-data` volume.
- If errors come from a bad client or caller, pause or rate-limit that caller while preserving healthy traffic.

#### Post-incident

Record impact, timeline, contributing conditions, and follow-up actions in a blameless postmortem. See [Lecture 1: Blameless Postmortems](../lectures/lec1.md#-slide-20--blameless-postmortems).

### Design questions

**e)** The five-minute duration filters brief spikes and avoids paging on one transient request failure.

**f)** A cause alert could page when CPU exceeds 80%. It may fire without user impact and can miss user-visible failures caused by other components.

**g)** More than 5% of pages with no user impact is a noisy alert; review its threshold or query.

## Bonus — External synthetic monitoring

| Metric | Prometheus | Checkly |
|---|---:|---:|
| Average latency p50 | Not available (no request-duration histogram) | Not measured |
| Average latency p95 | Not available (no request-duration histogram) | Not measured |
| Errors observed | 4xx errors observed during alert test | Not measured |

Checkly probe is not configured: the temporary Cloudflare tunnel returned HTTP 530 because the local network could not resolve Cloudflare edge DNS records. Checkly can detect public DNS, TLS, routing, and regional reachability failures that an in-network Prometheus target cannot see. Prometheus can detect detailed internal request error rates and metrics between synthetic probes that Checkly does not collect. Checkly reports the external user path from its probe regions, while Prometheus reports internal metrics. Neither view alone identifies every failure mode.





