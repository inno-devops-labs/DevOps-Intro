# Lab 1 submission
## curl outputs
### GET /health
```json
{
    "notes": 4,
    "status": "ok"
}
```
### GET /notes (before POST, 4 seed notes)
```json
[
    {
        "id": 3,
        "title": "DevOps mantra",
        "body": "If it hurts, do it more often.",
        "created_at": "2026-01-15T10:10:00Z"
    },
    {
        "id": 4,
        "title": "Endpoint cheat-sheet",
        "body": "GET /notes  GET /notes/{id}  POST /notes  DELETE /notes/{id}  GET /health  GET /metrics",
        "created_at": "2026-01-15T10:15:00Z"
    },
    {
        "id": 1,
        "title": "Welcome to QuickNotes",
        "body": "This is the project you'll containerize, deploy, monitor, and harden across all 10 labs.",
        "created_at": "2026-01-15T10:00:00Z"
    },
    {
        "id": 2,
        "title": "Read app/main.go first",
        "body": "Start by understanding the entry point \u2014 env vars, signal handling, graceful shutdown.",
        "created_at": "2026-01-15T10:05:00Z"
    }
]
```
### POST /notes
```json
{
    "id": 5,
    "title": "hello",
    "body": "first POST",
    "created_at": "2026-12-21T10:46:33.081271855Z"
}
```
### GET /notes (after POST, 5 notes)
```json
[
    {
        "id": 3,
        "title": "DevOps mantra",
        "body": "If it hurts, do it more often.",
        "created_at": "2026-01-15T10:10:00Z"
    },
    {
        "id": 4,
        "title": "Endpoint cheat-sheet",
        "body": "GET /notes  GET /notes/{id}  POST /notes  DELETE /notes/{id}  GET /health  GET /metrics",
        "created_at": "2026-01-15T10:15:00Z"
    },
    {
        "id": 5,
        "title": "hello",
        "body": "first POST",
        "created_at": "2026-12-21T10:46:33.081271855Z"
    },
    {
        "id": 1,
        "title": "Welcome to QuickNotes",
        "body": "This is the project you'll containerize, deploy, monitor, and harden across all 10 labs.",
        "created_at": "2026-01-15T10:00:00Z"
    },
    {
        "id": 2,
        "title": "Read app/main.go first",
        "body": "Start by understanding the entry point \u2014 env vars, signal handling, graceful shutdown.",
        "created_at": "2026-01-15T10:05:00Z"
    }
]
```
## Signature verification
```
commit c6edf1af28ec661f90188f8c01417260154fd926
Good "git" signature for theenormoss@gmail.com with ED25519 key SHA256:cpVPeNnmEw1UMiTCaFpwoObEI9z02+QPhZkZ0XF/mQQ
Author: theenormoss-cmd <theenormoss@gmail.com>
Date:   Mon Dec 21 10:49:16 2026 +0000

    docs(lab1): add outputs and explanation
```

## Verified Badge

![Verified badge](verified.png)

## Why signed commits matter

In March 2024, a backdoor was discovered in xz-utils, planted by a maintainer who had gradually gained the project's trust. Signed commits matter because they cryptographically tie every change to a specific key holder, which makes impersonation harder and gives a verifiable audit trail of who authored what. They don't prove the author's intent, though, so signing has to be combined with code review and other supply-chain controls.