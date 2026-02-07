# mgit (Go) – Complete Project Task List

## PHASE 0 — Foundation & Decisions (1–2 days)

### 0.1 Lock Core Principles

* [ ] mgit runs only on **install + clone**
* [ ] No wrapping `git pull/push`
* [ ] SSH preferred, tokens via credential helper
* [ ] No secrets in git config
* [ ] mgit uninstall does not break SSH repos

### 0.2 Repo & Tooling

* [ ] Create repo `mgit`
* [ ] Go version (≥ 1.21)
* [ ] Decide config format (YAML recommended)
* [ ] CLI framework (`cobra` or `urfave/cli`)
* [ ] Logging (`zap` or stdlib)

---

## PHASE 1 — Project Skeleton (1 day)

### 1.1 Directory Layout

```
mgit/
 ├─ cmd/
 │   ├─ mgit/
 │   └─ mgit-cred/
 ├─ internal/
 │   ├─ cli/
 │   ├─ config/
 │   ├─ ssh/
 │   ├─ account/
 │   ├─ provider/
 │   ├─ git/
 │   ├─ rules/
 │   ├─ token/
 │   └─ util/
 ├─ docs/
 └─ README.md
```

### 1.2 Build & Install

* [ ] `go build ./cmd/mgit`
* [ ] `go build ./cmd/mgit-cred`
* [ ] `mgit install` registers helper & checks env

---

## PHASE 2 — Configuration & State (Core) (2 days)

### 2.1 Config Paths

* [ ] `~/.config/mgit/config.yaml`
* [ ] `~/.config/mgit/accounts/`
* [ ] `~/.config/mgit/rules.yaml`

### 2.2 Config Loader

* [ ] Read / write YAML safely
* [ ] Version config (`version: 1`)
* [ ] Backward compatible loader

### 2.3 State Models

* [ ] Account model (ssh/token)
* [ ] Rule model (repo/org/user)
* [ ] Provider abstraction

---

## PHASE 3 — SSH Support (Critical) (3–4 days)

### 3.1 SSH Config Parser

* [ ] Parse `~/.ssh/config`
* [ ] Support:

  * Host blocks
  * Wildcards
  * IdentityFile (multiple)
  * Include directives

### 3.2 SSH Verification

* [ ] `ssh -T git@host`
* [ ] Parse provider handshake
* [ ] Detect provider + username

### 3.3 SSH Account Auto-Registration

* [ ] Create accounts from ssh scan
* [ ] Deduplicate safely
* [ ] Never write `.ssh/config`

---

## PHASE 4 — Provider System (2 days)

### 4.1 Provider Interface

```go
type Provider interface {
  Detect(url string) bool
  ParseRepo(url string) RepoInfo
  VerifySSH(output string) (username string)
  RequiredTokenScopes() []string
}
```

### 4.2 GitHub Provider

* [ ] SSH handshake parser
* [ ] HTTPS host matching
* [ ] Token scopes

### 4.3 GitLab Provider (optional v1+)

* [ ] SSH handshake parser
* [ ] Host variants

---

## PHASE 5 — Account Management (2 days)

### 5.1 Account Registry

* [ ] `mgit account list`
* [ ] `mgit account register`
* [ ] `mgit account remove`
* [ ] Validation & warnings

### 5.2 Token Storage

* [ ] OS keychain support (macOS first)
* [ ] Encrypted fallback
* [ ] Token lookup by provider+username

---

## PHASE 6 — Git Integration Layer (2 days)

### 6.1 Git Wrapper (Minimal)

* [ ] Execute git commands safely
* [ ] Capture stderr/stdout
* [ ] Dry-run support

### 6.2 Remote URL Rewriting

* [ ] SSH host alias rewrite
* [ ] Preserve path & refspec
* [ ] HTTPS untouched

---

## PHASE 7 — Rules Engine (Persistence) (2 days)

### 7.1 Rule Matching

* [ ] Match by:

  * Exact repo
  * Organization
  * Username
* [ ] Priority order

### 7.2 Rule Writer

* [ ] Ask once during clone
* [ ] Save explicit rules only
* [ ] Never auto-create rules

---

## PHASE 8 — `mgit clone` Command (Heart) (3 days)

### 8.1 Clone Flow

* [ ] Parse URL
* [ ] Resolve provider
* [ ] Resolve candidate accounts
* [ ] Apply rules
* [ ] Prompt user if needed

### 8.2 SSH Clone

* [ ] Rewrite URL
* [ ] Execute `git clone`

### 8.3 Token Clone

* [ ] Clone normally
* [ ] Write repo-local config:

```ini
[credential "https://host"]
  username = <user>
[mgit]
  account = <id>
```

---

## PHASE 9 — Credential Helper (`mgit-cred`) (Critical) (2 days)

### 9.1 Helper Protocol

* [ ] Implement `get`
* [ ] Ignore `store` & `erase`
* [ ] Read stdin, write stdout

### 9.2 Credential Resolution

* [ ] Read repo config
* [ ] Resolve account
* [ ] Fetch token securely
* [ ] Return credentials

### 9.3 Failure Handling

* [ ] Expired token detection
* [ ] Clear error messages
* [ ] No prompts

---

## PHASE 10 — Install & Adoption (1–2 days)

### 10.1 `mgit install`

* [ ] Scan ssh config (with consent)
* [ ] Install credential helper (optional)
* [ ] Verify environment

### 10.2 `mgit adopt`

* [ ] Detect existing repos
* [ ] Suggest identity binding
* [ ] Never auto-modify

---

## PHASE 11 — Safety, Doctor & Status (Optional but Strong) (1–2 days)

### 11.1 `mgit status`

* [ ] Show accounts
* [ ] Show rules
* [ ] Show repo bindings

### 11.2 `mgit doctor`

* [ ] SSH issues
* [ ] Token expiry
* [ ] Conflicting rules

---

## PHASE 12 — Testing & Hardening (3–4 days)

### 12.1 Unit Tests

* [ ] SSH parser
* [ ] Rule matcher
* [ ] URL rewrite logic

### 12.2 Integration Tests

* [ ] Clone via SSH
* [ ] Clone via token
* [ ] Multiple accounts same provider

### 12.3 Security Review

* [ ] Token never logged
* [ ] Config permissions enforced
* [ ] Panic-free helper

---

## PHASE 13 — Docs & Release (1 day)

### 13.1 Docs

* [ ] README quickstart
* [ ] Security model
* [ ] Uninstall guide

### 13.2 Release

* [ ] Versioning
* [ ] Binary builds
* [ ] Install script

---

## Final Timeline (Realistic)

| Phase                 | Time        |
| --------------------- | ----------- |
| MVP (SSH only)        | ~7 days     |
| Full v1 (SSH + token) | ~14–18 days |
| Polish                | +3–4 days   |

---

## Final Advice (Important)

**Build in this order:**

1. SSH scan + clone
2. Rules engine
3. Token helper

If SSH is rock-solid, users will forgive everything else.

When you’re ready, next we can:

* Design the exact Go structs
* Write the `mgit cred-helper` skeleton
* Lock CLI flags
* Draft the SSH parser logic

You’re building a tool people will quietly depend on. That’s the good kind of pressure.
