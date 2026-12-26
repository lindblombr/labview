# Labview — Specification

**Version:** 0.3.0 · **Date:** 2026-12-26 · **Status:** Draft — M1 implementation ready for review; not merged · **Platform:** Containerized Go backend + React/TypeScript UI; SQLite or PostgreSQL persistence

## 1. Vision & scope

Labview is a read-only inventory and dependency viewer for a flat home-lab network. The backend discovers entities and possible services, persists their state, and periodically refreshes it. The UI presents entity cards and a directed dependency graph.

Labview does **not** configure, control, or modify discovered network systems. Its only writes are to Labview's own database for discovery results and user-managed metadata. This distinction allows the requested metadata editing without turning Labview into a network management tool.

Non-goals: internet-scale discovery, service configuration, automated remediation, or changes to discovered devices.

## 2. Requirements

### 2.1 Entity model and persistence

| ID | Level | Requirement |
|---|---|---|
| ENT-1 | MUST | On the flat local network, a known entity's normalized MAC address is its stable primary key; IP address and hostname are mutable attributes. A discovery fixture with the same MAC and a changed IP/hostname must not create a duplicate entity. |
| ENT-2 | MUST | Initial discovery creates MAC-keyed entity records for responders with known MACs, with IP, hostname, availability, and ports/services where known. Responders without a discoverable MAC are held as pending observations until a MAC is known and are not assigned temporary entity identities; unknown optional values remain unset. |
| DB-1 | MUST | The backend persists entities, services, metadata, directed dependencies, verification history, and retry state using versioned database migrations; integration tests verify persistence across a restart on each supported engine. |
| DB-2 | MUST | Support SQLite for simple use cases and testing and PostgreSQL for larger deployments; engine-specific integration tests verify the same persistence behavior. |

### 2.2 Discovery and service verification

| ID | Level | Requirement |
|---|---|---|
| DIS-1 | MUST | Initial discovery scans configured local network ranges using ICMP echo and creates records for addresses that respond; a fake-discovery test verifies responder creation. |
| DIS-2 | MUST | Discovery uses mDNS/Bonjour and best-effort DNS for hostname resolution and available local neighbor/ARP data for MAC resolution; unresolved values remain unknown. Mocked resolver and neighbor-data tests verify the behavior. |
| DIS-3 | MUST | A periodic task runs every 15 minutes to discover new entities and services and to refresh existing records; a fake-clock scheduler test verifies the interval. |
| SVC-1 | MUST | Service discovery probes a configured range of TCP ports and records ports returning SYN-ACK as possible services; it does not issue application-level configuration or control commands. A fake TCP responder test verifies this behavior. |
| SVC-2 | MUST | Failed service verifications enter a persistent retry queue and are retried up to five times; after the retries are exhausted, the service is flagged `unverified` and the transition timestamp is recorded. Fake-clock retry tests verify the count, final state, and timestamp. |
| SVC-3 | MUST | The post-retry `down`/`unverified` transition timestamp starts a one-week scope window. If a successful verification clears that state even once during the window, the window is terminated and normal availability is restored. If the state is not cleared during the week and the week elapses, the service is removed from the entity. Fake-clock state-machine tests verify timestamping, clearing, and removal. |
| SVC-4 | SHOULD | Service records retain port, protocol, possible service name, status, first-seen time, last-seen time, and last-successful-verification time. |

### 2.3 Metadata and dependencies

| ID | Level | Requirement |
|---|---|---|
| META-1 | MUST | Each entity supports optional title, description, key-value tags, and extensible structured metadata; omitted fields remain unset. CRUD tests verify persistence and retrieval. |
| META-2 | MUST | Users can create, update, and delete directed dependency relationships between entities; an edge A → B means A depends on B. Tests verify relationship persistence, validation, and deletion. |
| META-3 | MUST | Metadata and dependency writes affect only Labview's database and never modify a discovered network device. |

### 2.4 Device enrichment

| ID | Level | Requirement |
|---|---|---|
| ENR-1 | MUST | A periodic task attempts to identify an entity from its MAC address by calling a configured web-search-capable agent. The agent response is structured and may include description, make, model, documentation/product links, and an extensible additional-metadata object. A fake-agent test verifies the request and response contract. |
| ENR-2 | MUST | Agent-supplied enrichment metadata is persisted separately from user-managed metadata with source and timestamp; it must not overwrite user-managed fields without explicit review. Unknown or unsupported fields are omitted rather than fabricated. Tests verify persistence, provenance, review enforcement, and malformed/empty-response handling. |
| ENR-3 | SHOULD | Enrichment failure does not block discovery or service verification and is recorded as an operational error. |

### 2.5 UI

| ID | Level | Requirement |
|---|---|---|
| UI-1 | MUST | Card view presents one card per entity with IP, hostname, MAC address, availability, ports/services, and any populated optional metadata, using backend API data. Component or recorded acceptance tests verify the fields. |
| UI-2 | MUST | Card view provides controls to manage title, description, key-value tags, and directed dependencies; edits update only Labview records. A UI acceptance test verifies the edit flow. |
| UI-3 | MUST | Graph view renders the same directed dependency data as card view, including A → B dependency direction and dependency chains; a fixture-based test verifies the rendered relationships. |
| UI-4 | MUST | The UI follows the lab4t.xyz design system (Space Grotesk + JetBrains Mono, dark navy palette, brand-derived accent, simple navigation); a recorded visual acceptance run verifies it. |
| UI-5 | MUST | The UI exposes a review action for agent-supplied enrichment metadata; accepting that review is required before user-managed fields can be overwritten. A UI acceptance test verifies the review flow. |

### 2.6 Safety and operations

| ID | Level | Requirement |
|---|---|---|
| SAF-1 | MUST | Labview must not send commands that modify, configure, or control discovered systems; permitted network operations are limited to the discovery probes and read-only lookups in this SPEC. A static audit and fake-network tests verify the boundary. |
| SAF-2 | MUST | Before any live scan or deployment, show the exact targets/commands and obtain explicit user approval; no live network scanning is part of repository bootstrap. A recorded approval is required for each live acceptance run. |
| SAF-3 | MUST | Secrets and agent/session artifacts are never committed or included in pushed history; a pre-push scan verifies this. |
| OPS-1 | SHOULD | Network ranges, TCP port ranges, database settings, and enrichment-agent configuration are externalized; no credentials are written to the repository. |

## 3. Milestones

| M | Scope | Exit criteria | Status |
|---|---|---|---|
| M0 | Repository bootstrap and governance | Confirmed repository contains SPEC.md, AGENTS.md, .gitignore, and initial skeleton on `main`. | DONE 2026-12-26 — initial commit prepared; public repository `lindblombr/labview` created. |
| M1 | Persistence and domain model | Database migrations and entity, metadata, and dependency tests pass. | IN PROGRESS — M1 implementation and verification complete; awaiting review/merge. |
| M2 | Discovery and service lifecycle | ICMP, mDNS/DNS, TCP service, 15-minute scheduling, retry, and one-week lifecycle tests pass; live acceptance requires approval. | BLOCKED — awaiting M1 and approved live targets. |
| M3 | Card, metadata, and graph UI | UI acceptance tests and recorded visual check pass against the lab4t design system. | BLOCKED — awaiting M2 API. |
| M4 | Enrichment and product presence | Fake-agent enrichment contract tests pass; product page, releases page, and source-repository link are grounded in shipped behavior. | BLOCKED — awaiting M3 and agent configuration. |

## 4. Decision log

1. **Read-only network scope (2026-12-26)** — Labview may write its own discovery and metadata records, but must not modify discovered systems. This reconciles the read-only network constraint with the requested metadata editing. Rejected: forbidding all writes, which would make metadata management impossible; allowing network configuration, which violates the safety constraint.
2. **MAC-based entity identity (2026-12-26)** — The flat local network makes normalized MAC address the stable identity, while IP and hostname can change. Rejected: IP- or hostname-based primary keys, which are less stable.
3. **Shared lab4t presentation (2026-12-26)** — The UI will use the lab4t.xyz design system rather than a separate visual language. Rejected: an unrelated custom theme.
4. **Stack remains provisional (2026-12-26)** — Go is the application language; PostgreSQL is proposed but not yet confirmed, and no UI framework or deployment platform is pinned in this draft. Rejected: inventing implementation details before repository bootstrap and user confirmation.
5. **Repository bootstrap (2026-12-26)** — User explicitly confirmed `labview` as the repository name and public visibility. Rejected: `labview-network` and private visibility; the confirmed name and choice are recorded here for traceability.
6. **Dual database support (2026-12-26)** — Supersedes the PostgreSQL-only proposal in decision 4. SQLite supports simple use cases and testing; PostgreSQL supports larger deployments. Rejected: PostgreSQL-only and SQLite-only deployments.
7. **React + TypeScript with containerized deployment (2026-12-26)** — Supersedes the provisional UI/deployment portion of decision 4. This matches the selected application stack. Rejected: Go templates with local-macOS deployment and other UI frameworks.
8. **Pending observations for MAC-less responders (2026-12-26)** — Responders without a discoverable MAC remain pending observations until a MAC is known, preserving MAC-based identity. Rejected: temporary IP-based identities or generated placeholder MACs.
9. **Service adverse-state window (2026-12-26)** — The timestamp when the post-retry `down`/`unverified` state is first recorded starts a one-week window. Clearing that state even once during the week terminates the window; expiry without clearing removes the service. Rejected: starting the window at the first failed check or requiring continuous failure for the entire week.
10. **Enrichment provenance and review (2026-12-26)** — Agent-supplied metadata is stored separately with provenance and requires review before overwriting user-managed fields. Rejected: automatic overwrite or merging without provenance.

## 5. Open questions

1. **OQ-1 — Repository gate: RESOLVED (2026-12-26)** — User confirmed repository name `labview` and public visibility; see decision 5.
2. **OQ-2 — Stack: RESOLVED (2026-12-26)** — SQLite for simple use cases/testing and PostgreSQL for larger deployments; React + TypeScript UI with containerized deployment; see decisions 6 and 7.
3. **OQ-3 — MAC-less responders: RESOLVED (2026-12-26)** — Hold pending observations until a MAC is known; see decision 8.
4. **OQ-4 — Service state machine: RESOLVED (2026-12-26)** — The post-retry `down`/`unverified` timestamp starts the one-week window; clearing even once during the week terminates it; expiry without clearing removes the service; see decision 9.
5. **OQ-5 — Enrichment precedence: RESOLVED (2026-12-26)** — Store agent metadata separately with provenance and require review before overwriting user fields; see decision 10.

No unresolved open questions remain in this version.

## 6. Verified facts appendix

Probe date: 2026-12-26.

- Fetched the canonical `STANDARD.md`, `templates/SPEC.md`, and `templates/AGENTS.md` from `lindblombr/lab4t-framework` `main`.
- `gh` is authenticated as `lindblombr`; git 2.54.0 and gh 2.106.1 are installed. `go` was not found on PATH during this probe.
- `gh repo view lindblombr/labview` did not find an accessible repository. No `~/work/labview` repository existed before this draft was staged.
- Most listed fleet repositories are public, but private repositories also exist; visibility therefore requires an explicit choice rather than an assumed default.
- The local lab4t-web SPEC defines the shared design system as Space Grotesk + JetBrains Mono with a dark navy palette and brand-derived accent.
- M1 implementation and tests exist locally on `issue-3-persistence-domain-model`; no live network scan or deployment has been performed. Repository bootstrap is recorded in decision 5.
