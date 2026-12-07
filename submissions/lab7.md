# Lab 7 — Configuration Management

## Task 1

The VM uses Ubuntu 22.04. `vagrant validate` succeeded. `vagrant ssh-config` reported host `127.0.0.1`, port `2222`, user `vagrant`, and key `.vagrant/machines/default/virtualbox/private_key`. The host port is `18081` and forwards to guest port `8080`.

The playbook was run inside the VM with Ansible 2.10.7 and the local inventory `ansible/files/local-inventory.ini`:

```text
PLAY RECAP *********************************************************************
localhost                  : ok=9    changed=4    unreachable=0    failed=0    skipped=5    rescued=0    ignored=0
```

```text
curl.exe -sS http://127.0.0.1:18081/health
{"notes":4,"status":"ok"}

curl.exe -sS http://127.0.0.1:18081/notes
[{"id":1,"title":"Welcome to QuickNotes","body":"This is the project you'll containerize, deploy, monitor, and harden across all 10 labs.","created_at":"2026-01-15T10:00:00Z"},{"id":2,"title":"Read app/main.go first","body":"Start by understanding the entry point — env vars, signal handling, graceful shutdown.","created_at":"2026-01-15T10:05:00Z"},{"id":3,"title":"DevOps mantra","body":"If it hurts, do it more often.","created_at":"2026-01-15T10:10:00Z"},{"id":4,"title":"Endpoint cheat-sheet","body":"GET /notes  GET /notes/{id}  POST /notes  DELETE /notes/{id}  GET /health  GET /metrics","created_at":"2026-01-15T10:15:00Z"}]
```

### Design questions

**a)** `command` runs a command but does not compare system state with the desired state. Modules such as `file`, `copy`, and `systemd` check the requested state and only change resources when needed. This makes repeated runs safe and predictable.

**b)** A handler runs at the end of a play when a notifying task reports `changed`. It does not run when the task is unchanged or skipped. Notifications are coalesced, avoiding unnecessary restarts.

**c)** Use role defaults for overridable baseline values, `group_vars` for VM environment values, and playbook vars for values specific to this play. Keep secrets in Ansible Vault.

**d)** Facts are not used here, so `gather_facts: false` avoids collecting them on every run. Enable it if tasks need OS, architecture, or other host facts.

## Task 2

Second run:

```text
PLAY RECAP *********************************************************************
localhost                  : ok=7    changed=0    unreachable=0    failed=0    skipped=5    rescued=0    ignored=0
```

With `listen_addr=:9090`, only the unit template changed among the deployment tasks and the restart handler ran:

```text
TASK [Render QuickNotes systemd unit] ******************************************
changed: [localhost]
RUNNING HANDLER [Restart QuickNotes] *******************************************
changed: [localhost]

PLAY RECAP *********************************************************************
localhost                  : ok=9    changed=2    unreachable=0    failed=0    skipped=5    rescued=0    ignored=0
```

`--check --diff` with `listen_addr=:9091` showed:

```diff
--- before: /etc/systemd/system/quicknotes.service
+++ after: /root/.ansible/tmp/ansible-local-5520qoqvewfc/tmp0pvfod6w/quicknotes.service.j2
@@ -8,7 +8,7 @@
 User=quicknotes
 Group=quicknotes
 WorkingDirectory=/var/lib/quicknotes
-Environment="ADDR=:9090"
+Environment="ADDR=:9091"
 Environment="DATA_PATH=/var/lib/quicknotes/notes.json"
 Environment="SEED_PATH=/var/lib/quicknotes/seed.json"
 ExecStart=/usr/local/bin/quicknotes
```

**e)** `file` checks the requested type, owner, group, and mode. `template` renders the file and compares its content and attributes with the destination.

**f)** An `echo` shell command does not compare desired and current state, can report changes on every run, and is fragile around quoting and permissions. It also provides no reliable check-mode prediction or useful file diff.

**g)** `--diff` exposes the actual proposed content change, such as an incorrect address or path, which plain `--check` does not show.

## Bonus Task

Artifacts: `ansible/files/local-inventory.ini`, `ansible/templates/ansible-pull.service.j2`, `ansible/files/ansible-pull.timer`. The playbook installs them when `ansible_pull_enabled` is set to `true`.

The timer was not enabled. No successful pull log or commit-to-convergence timeline is available because the branch has not been pushed.

**h)** Pull mode avoids requiring a control node with persistent inbound SSH access and credentials for every VM. The VM initiates an outbound Git connection; repository access and local privilege still need protection.

**i)** The Kubernetes equivalent is GitOps, commonly implemented with Argo CD or Flux. `ansible-pull` similarly fetches declarative state and periodically reconciles the node to it.
