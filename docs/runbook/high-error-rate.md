# QuickNotes high error rate

## What this alert means

More than 5% of QuickNotes requests returned 4xx or 5xx responses in both the last minute and last five minutes, continuously for five minutes.

## Triage steps

1. Check `http://localhost:19090/targets`; confirm the `quicknotes` target is `UP`.
2. Check `http://localhost:18082/health` and inspect `docker compose logs --since=10m quicknotes` for startup, persistence, or request errors.
3. In Prometheus, compare `quicknotes_http_responses_by_code_total` by `code` with `quicknotes_http_requests_total`; identify whether errors are 4xx client requests or 5xx service failures.
4. Check the latest deployment or configuration change and verify whether `/notes` and `/metrics` respond normally.

## Mitigations

- Roll back the most recent QuickNotes image or configuration change.
- Restart the QuickNotes service with `docker compose restart quicknotes`; do not remove the `quicknotes-data` volume.
- If errors are caused by a bad client or caller, pause or rate-limit that caller while preserving healthy traffic.

## Post-incident

Record impact, timeline, contributing conditions, and follow-up actions in a blameless postmortem. See [Lecture 1: Blameless Postmortems](../../lectures/lec1.md#-slide-20--blameless-postmortems).
