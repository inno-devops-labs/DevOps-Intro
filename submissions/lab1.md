# Lab 1 submission

Environment: Go 1.24+, Git (SSH signing enabled), OpenSSH client, Linux.

## Task 1 — SSH Commit Signing & First Signed Commit

### 1.1 Fork & remotes

- Forked `inno-devops-labs/DevOps-Intro` to `github.com/daduam/DevOps-Intro`.
- `origin` → `git@github.com:daduam/DevOps-Intro.git` (SSH, authentication key uploaded).

### 1.2 QuickNotes running locally

Started with `go run .` from `app/` (fresh `data/notes.json` from the 4 seed notes):

```
2026/12/30 01:10:33 quicknotes listening on :8080 (notes loaded: 4)
```

`curl -s http://localhost:8080/health | python3 -m json.tool`:

```json
{
    "notes": 4,
    "status": "ok"
}
```

`curl -s http://localhost:8080/notes | python3 -m json.tool` (4 seed notes):

```json
[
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
    },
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
    }
]
```

`curl -s -X POST http://localhost:8080/notes -H 'Content-Type: application/json' -d '{"title":"hello","body":"first POST"}' | python3 -m json.tool`:

```json
{
    "id": 5,
    "title": "hello",
    "body": "first POST",
    "created_at": "2026-12-30T01:10:33.626854975Z"
}
```

After the POST, `GET /notes` returned **5** notes (4 seed + 1 created), and `/health` reported `"notes": 5`.

### 1.3 SSH signing configuration

```bash
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519.pub
git config --global commit.gpgsign true
git config --global tag.gpgsign true
```

The same `~/.ssh/id_ed25519.pub` is registered on GitHub twice: once as **Authentication Key**
(used for `git clone`/`push` over SSH) and once as **Signing Key** (gives commits the Verified badge).

### 1.4 Signed commit

`git log --show-signature -1`:

```
commit 0b4b8c50a198b2063b1d37a87e82aafc95cd9420
Good "git" signature for jkampadujnr@gmail.com with ED25519 key SHA256:TJkA7kCSCHz8KHmsgBQUiqk8rKmvFi3B4Xap2veI9SI
Author: Joseph Ampadu <jkampadujnr@gmail.com>
Date:   Wed Dec 30 01:04:48 2026 +0000

    docs(lab1): start submission

    Signed-off-by: Joseph Ampadu <jkampadujnr@gmail.com>
```

### 1.5 Verified badge

![Verified badge on GitHub](screenshots/lab1-verified.png)

Commit `0b4b8c5` on `feature/lab1` shows the green **Verified** badge on GitHub. The same key
(`~/.ssh/id_ed25519.pub`) is registered both as an Authentication Key and as a Signing Key, so
GitHub reports `{"verified": true, "reason": "valid"}` for the commit.

### Why signed commits matter

Git records whatever name and email you put in `git config`, so an unsigned commit is an
unauthenticated claim — anyone can author a commit that looks like it came from a maintainer.
In March 2024 the xz-utils backdoor landed through exactly this kind of provenance gap: an
attacker using the account `JiaT75` spent two years earning trust as a maintainer and then slipped
a backdoor into a release that would have compromised SSH on affected Linux systems. A signed
commit gives reviewers a cryptographic statement that the commit was made by the holder of a
specific key, which makes impersonation and silent tampering in a supply chain much harder.

## Notes / issues encountered

- Started QuickNotes once with an existing `data/notes.json`, so `/health` showed 6 notes. Removed
  the file so `ensureSeeded` re-created it from `seed.json` and the run matched the expected
  4 → 5 sequence.
- `git commit` needs `-S` only if `commit.gpgsign` is false; with it set, plain `git commit` signs too.
