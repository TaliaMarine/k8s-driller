# Kubernetes Driller (KubePressure-Lens) — Specification

## 1. Overview

Kubernetes Driller is a read-only, real-time cluster visualization application. It bridges node hardware
capacity, workload resource configuration (requests/limits), and live consumption, surfacing
misconfigurations and pressure bottlenecks visually and immediately.

**Product name used internally during design:** KubePressure-Lens (the visualization concept). Binary/Helm
release name: `k8s-driller`.

### 1.1 Goals

- Give operators an at-a-glance, visual answer to "which nodes/pods are under pressure, and why?"
- Make missing or misconfigured requests/limits impossible to miss ("Wild West" flag).
- Surface overcommit risk (sum of limits > node capacity) per node.
- Classify individual pods into pressure states (OOM-Risk, Throttling-Risk, Wasteful) computed from live +
  historical data.
- Push updates to the UI as soon as the backend observes a relevant change — not just on a fixed poll
  interval.
- Be simple to install into any cluster via Helm, with sane RBAC and no mandatory external dependencies
  beyond `metrics-server`.

### 1.2 Non-goals (v1)

- No write/remediation actions against the cluster (no patch, scale, cordon, drain, delete, exec, restart).
  The app never mutates workloads or nodes it observes. Recommended values are surfaced for the operator to
  apply themselves (e.g. copy-paste, or export as YAML) via a separate change process (kubectl/GitOps).
- No log streaming or exec-into-pod terminal.
- No multi-cluster management from a single instance — one deployment watches one cluster.
- No namespace-scoped viewer restrictions — any authenticated viewer sees the whole cluster.
- No bundled long-term metrics storage — Prometheus (external, pre-existing) is the only history source.

## 2. Architecture Overview

```
                    ┌─────────────────────────────────────────────┐
                    │              Kubernetes Cluster              │
                    │                                               │
                    │  ┌──────────────┐   ┌────────────────────┐   │
                    │  │ kube-apiserver│   │ metrics-server API │   │
                    │  │ (watch/list)  │   │  (metrics.k8s.io)  │   │
                    │  └──────┬───────┘   └─────────┬──────────┘   │
                    │         │                     │              │
                    │  ┌──────▼─────────────────────▼───────────┐  │
                    │  │        k8s-driller backend (Go)         │  │
                    │  │  - Informers (Node/Pod/Deploy/RS/STS/DS)│  │
                    │  │  - Metrics poller (metrics-server)      │  │
                    │  │  - Prometheus client (history/recs)     │  │
                    │  │  - Pressure/state calculation engine    │  │
                    │  │  - CRD store (roles, alert config)      │  │
                    │  │  - OIDC auth + admin-token bootstrap    │  │
                    │  │  - SSE hub (fan-out to clients)         │  │
                    │  │  - Alert/webhook dispatcher             │  │
                    │  └──────────────┬───────────────────────┬─┘  │
                    │                 │ SSE (HTTP/1.1 chunked  │    │
                    │                 │  or HTTP/2 stream)     │    │
                    └─────────────────┼────────────────────────┼───┘
                                       │                        │
                                       ▼                        ▼
                          ┌───────────────────────┐   ┌─────────────────┐
                          │  Vue3 + Vuetify SPA    │   │ Slack / generic │
                          │  (dark/light, reactive)│   │ webhook targets │
                          └───────────────────────┘   └─────────────────┘

              (optional, external, pre-existing)
              ┌────────────────────┐
              │     Prometheus      │◄─── scraped from kube-state-metrics / cAdvisor,
              │ (history + recs)    │      not deployed or managed by this app
              └────────────────────┘
```

### 2.1 Data flow summary

1. Backend starts informers against Nodes, Pods, Deployments, ReplicaSets, StatefulSets, DaemonSets.
2. On every relevant informer event (add/update/delete), the backend recomputes the affected node's and
   pod's derived state and pushes a diff to subscribed SSE clients — this is the primary "reactive" path,
   not a timer.
3. In parallel, a lightweight poller (default every 15s, configurable) queries `metrics.k8s.io` for
   node/pod live CPU & memory usage. New readings are merged into state and also trigger an SSE push (usage
   changes don't have a native watch API, so this is the one necessarily-polled path).
4. Prometheus (if configured) is queried on-demand (dashboard load, or a background refresh every N
   minutes) for 24h+ historical usage, used only for: (a) the "Wasteful" pressure state, and (b)
   recommended request/limit calculation. Prometheus is never on the live-update hot path.
5. All computed state is held in-memory (a single process, no external cache required). CRDs hold the only
   state that must survive a restart: user role assignments and alert/webhook configuration.
6. The alert dispatcher evaluates threshold crossings as state is recomputed and fires webhook/Slack
   notifications independently of whether any UI client is connected.

## 3. Tech Stack

| Layer | Choice |
|---|---|
| Backend language | Go 1.27+ |
| K8s client | `client-go`, informer/lister pattern (no controller-runtime needed — no CRD reconciliation loops beyond simple CRUD) |
| Metrics (live) | `metrics.k8s.io` via the Kubernetes metrics client (`metrics-server` must be installed in-cluster; documented as a prerequisite) |
| Metrics (history/recs) | Prometheus HTTP API (PromQL), official `prometheus/client_golang/api` |
| Realtime transport | Server-Sent Events only (`text/event-stream`), no WebSocket server |
| Auth | OIDC (`coreos/go-oidc` or `golang.org/x/oauth2`) for user login; a separate bootstrap **admin token** (env var/Secret) for first-run role assignment |
| State storage | Kubernetes CRDs (via a small CRD group `driller.dev`) — no database, no PVC |
| Frontend framework | Vue 3 (Composition API) |
| State management | Pinia (holds the SSE-derived reactive cluster/node/pod state) |
| UI library | Vuetify 4+ (Material 3 component set — cards, progress-linear, badges, theming) |
| Build tooling | Vite |
| Packaging | Single Docker image serving the built SPA as static assets from the Go binary, + Helm chart |
| Deployment | Kubernetes native, Helm chart, generic ingress support (ingress-nginx **and** Gateway API `HTTPRoute`) |

## 4. Backend Design

### 4.1 Components

- **Watcher/Informer layer** — SharedInformers for `Node`, `Pod`, `Deployment`, `ReplicaSet`,
  `StatefulSet`, `DaemonSet`. Used for topology, ownership resolution (pod → controller), and requests/limits
  (read directly from pod specs — no polling needed for these).
- **Metrics poller** — periodic `metrics.k8s.io` NodeMetrics/PodMetrics list, default interval 15s
  (configurable via Helm value), jittered to avoid thundering herd on large clusters.
- **Prometheus client** — issues PromQL range queries on demand:
  - 24h avg/max CPU & memory usage per pod (for Wasteful detection & recommendations).
  - Cluster/node historical trend charts (secondary, "history" tab).
  - Recommended request = `max(p95_usage_24h, safety_margin)`; recommended limit = configurable multiple of
    recommended request (default 2x for CPU burst headroom, 1.5x for memory) — exact formula must be
    tunable via Helm values (see §9).
  - If Prometheus is not configured, all Prometheus-derived features (Wasteful tag, recommendations,
    history charts) degrade gracefully to "unavailable" with a clear UI message — they are not required for
    the app to function.
- **State/pressure engine** — pure functions over the merged view (spec + live + optional history) that
  compute:
  - Per-node: CPU/Mem allocated-vs-capacity %, live-vs-capacity %, overcommit flag (limits sum > 100%
    capacity), health label (Healthy / CPU Pressure / Mem Pressure / Overcommit).
  - Per-pod: Wild-West flag (missing request/limit, per resource), OOM-Risk, Throttling-Risk, Wasteful,
    and the raw usage/request/limit triple for the Delta Visualizer.
- **CRD store** — thin CRUD wrapper over two custom resources (cluster-scoped, see §5):
  `DrillerUserRole` and `DrillerAlertConfig`.
- **Auth module**:
  - OIDC login (Authorization Code + PKCE) → on first login, a user gets an implicit `viewer` role unless a
    `DrillerUserRole` already exists for their subject.
  - A separate **admin bootstrap token** (random value in a Secret, resolved by the app itself at startup —
    see §4.2 — not mounted via `secretKeyRef`) grants a one-time-use-per-session "break glass" admin API
    scope, used solely to promote the first real admin user(s) via the Role Management screen. Once at
    least one OIDC user holds `admin`, routine role changes happen through that UI/API, not the token.
  - Session cookies are signed, `HttpOnly`, `Secure`, `SameSite=Lax`.
- **SSE hub** — one broadcast channel per logical topic (`cluster`, `node:<name>`, `alerts`); clients
  subscribe to the topics their current view needs; hub fans out JSON-patch-style diffs, with an initial
  full snapshot on connect and a periodic heartbeat comment (`:keepalive`) to keep proxies/ingress from
  timing out the stream.
- **Alert dispatcher** — evaluates configured thresholds (e.g. "node mem live > 90%", "pod OOM-Risk",
  "overcommit detected") against recomputed state; deduplicates/debounces (won't refire on every recompute
  while a condition persists) and posts to configured Slack incoming-webhook URL(s) and/or generic webhook
  URL(s) as JSON.

### 4.2 Read-only guarantee

The backend's ServiceAccount is granted **only** `get`/`list`/`watch` verbs on cluster/workload resources
(see §8.2 RBAC). There is no code path in the backend that issues a `create`/`update`/`patch`/`delete`
against a node, pod, or workload controller. This is enforced both by RBAC (defense in depth) and by simply
not implementing those client calls.

**One explicit, documented exception:** the app owns two runtime Secrets in its own namespace — the
session-signing key and the admin bootstrap token (§4.1) — and is granted `create` on `secrets` (namespace-
scoped, not cluster-wide) to generate them itself if they don't already exist, gated per-secret by
`autoGenerate` in `values.yaml` (§8.4; both default `true`; RBAC drops the `create` verb entirely when
both are `false`, see §8.2). This replaced an earlier chart-side design that generated these with Helm's
`randAlphaNum` plus a `lookup`-based "preserve across upgrades" trick — that isn't GitOps-safe: `lookup`
evaluates empty under `helm template` (what ArgoCD, Flux, and any dry-run tooling actually render), so every
such render minted a fresh random Secret, and a GitOps controller with self-heal enabled reapplied that
fresh value on every reconcile — silently rotating the admin bootstrap token and invalidating every signed
session cookie on a live deployment. `create` can't be scoped to specific resource names in Kubernetes RBAC
(the object doesn't exist yet at authorization time), so this is "may create any Secret in its own
namespace" — the narrowest expression available, not name-restricted. Operators who'd rather keep the app
fully read-only can set `autoGenerate: false` on both and supply the Secrets themselves (Vault, SOPS,
External Secrets Operator, etc.) — see §8.4.

## 5. Data Model (CRDs)

Group: `driller.dev/v1alpha1`, cluster-scoped.

### 5.1 `DrillerUserRole`

```yaml
apiVersion: driller.dev/v1alpha1
kind: DrillerUserRole
metadata:
  name: <sanitized-oidc-subject-hash>
spec:
  subject: "oidc|1234567890"     # OIDC `sub` claim (issuer-qualified)
  email: "alice@example.com"     # display only
  role: admin | viewer
  updatedBy: "oidc|admin-sub"
  updatedAt: "2026-08-01T12:00:00Z"
```

### 5.2 `DrillerAlertConfig`

```yaml
apiVersion: driller.dev/v1alpha1
kind: DrillerAlertConfig
metadata:
  name: default
spec:
  webhooks:
    - type: slack | generic
      url: <string, stored as a referenced Secret name, not inline>
      enabled: true
  thresholds:
    nodeMemLivePct: 90
    nodeCpuLivePct: 90
    overcommitEnabled: true
    oomRiskEnabled: true
    throttlingRiskEnabled: true
  debounceMinutes: 15
```

Webhook URLs are secrets by reference (`secretRef`) — never stored in the CRD spec in plaintext, to keep
them out of `kubectl get` output and audit logs.

## 6. API Design

All endpoints under `/api/v1`, JSON, session-cookie authenticated (except `/healthz`, `/readyz`,
`/api/v1/auth/*`).

### 6.1 REST

| Method | Path | Role | Purpose |
|---|---|---|---|
| GET | `/api/v1/cluster/summary` | viewer | Cluster totals snapshot (CPU/Mem alloc vs live) |
| GET | `/api/v1/nodes` | viewer | List nodes with computed pressure state |
| GET | `/api/v1/nodes/{name}/pods` | viewer | Pods scheduled on a node, grouped by namespace/controller |
| GET | `/api/v1/pods` | viewer | All active pods across every node, for the cluster-wide Workloads view |
| GET | `/api/v1/pods/{namespace}/{name}` | viewer | Pod detail: usage/request/limit triple, pressure tags |
| GET | `/api/v1/pods/{namespace}/{name}/recommendation` | viewer | Simple Prometheus-derived recommendation: `p95` usage over a fixed lookback (default 24h) plus a flat headroom (404 if Prometheus unconfigured or insufficient history) |
| GET | `/api/v1/pods/{namespace}/{name}/analysis` | viewer | Analysis tab payload: up to 30 days of raw usage samples, summary statistics, and the CV-weighted/peak-bucketed recommendation (§9.1) (404 if Prometheus unconfigured or no history) |
| GET | `/api/v1/pods/{namespace}/{name}/manifest` | viewer | Details tab payload: the pod's raw manifest as YAML, plus its owning controller's raw manifest as YAML if it has one (both fetched read-only via the dynamic client; `metadata.managedFields` stripped) |
| GET | `/api/v1/history/nodes/{name}` | viewer | Historical trend series for charts (Prometheus-backed) |
| GET | `/api/v1/auth/me` | any authenticated | Current user, role, session expiry |
| POST | `/api/v1/auth/login` \| `/callback` | public | OIDC flow |
| POST | `/api/v1/auth/logout` | any authenticated | Clear session |
| GET | `/api/v1/admin/users` | admin | List all `DrillerUserRole` |
| PUT | `/api/v1/admin/users/{subject}/role` | admin | Change a user's role |
| GET/PUT | `/api/v1/admin/alerts/config` | admin | View/update `DrillerAlertConfig` |
| POST | `/api/v1/admin/alerts/test` | admin | Fire a test notification to configured webhooks |
| GET | `/healthz`, `/readyz` | public | Liveness/readiness |

### 6.2 SSE streams

| Path | Topic | Payload |
|---|---|---|
| `/api/v1/stream/cluster` | Cluster + all-nodes summary | Full snapshot on connect, then incremental patches |
| `/api/v1/stream/nodes/{name}` | One node's pods/pressure | Snapshot + patches, used by the drilldown view |
| `/api/v1/stream/nodes/{name}/distribution` | One node's pods, including not-Ready and recently-deleted ones | Feeds the Distribution honeycomb only (§7.1) — every other view/count uses the topic above instead |
| `/api/v1/stream/workloads` | All pods across every node | Snapshot + patches, used by the cluster-wide Workloads view |
| `/api/v1/stream/workloads/distribution` | All pods across every node, including not-Ready and recently-deleted ones | Cluster-wide counterpart to the node-scoped distribution topic; the Namespace Drilldown's honeycomb filters this client-side |
| `/api/v1/stream/attention` | Ranked "needs attention" list | Snapshot on every recompute: `{items, counts}`, `items` already ordered most important first (§9.2) |
| `/api/v1/stream/alerts` | Fired alerts (for an in-app toast/notification feed) | Event per alert fired |

Event format: standard SSE `event:` + `data:` (JSON), with `event: snapshot` on connect and
`event: patch` thereafter, so the client can apply the same reducer either way.

## 7. Frontend Design

### 7.1 Views

The app bar's left side holds two section tabs — **Nodes** and **Workloads** — deciding which of the two
cluster views is shown first; the app title sits centered regardless of which admin-only buttons or user
menu items appear on the right, so it doesn't visually drift depending on role.

1. **Cluster Dashboard** (`/`, "Nodes" tab) — header (cluster name, connection/live indicator, theme
   toggle), cluster totals bar, a resource-visualization card, a node name filter, then a responsive grid of
   Node Cards. Node card size/saturation scales with pressure; dual layered progress bars (allocation layer +
   live-usage overlay layer); overcommit banner when applicable; a pod count plus how many of those pods
   currently run over their request.

   The resource-visualization card mirrors the one above the pod lists on the Node Drilldown/Workloads views
   (§7.1 items 2–3), but one cell per *node* instead of per pod/workload: "By Node" (treemap), "Bars"
   (stacked distribution bars), and "Distribution" — one hexagon per node, colored by the node's own Health
   classification (the same severity mapping as the card's chip/border) rather than a usage-ratio gradient,
   since a node's Health already is the verdict. Clicking a node cell in any of the three filters the Node
   Card grid below via the name filter field, exactly like clicking a workload cell filters the pod list on
   the other views.

   Above the resource-visualization card sits **Needs attention** (`AttentionPanel`): the backend's ranked
   list (§9.2) shown in the order it arrives — the client never re-sorts — each row carrying a severity
   word and icon (never colour alone), a one-line "why", and a link to where it can be acted on (a node or
   namespace drilldown, or the Workloads list opened on that pod via `?pod=&ns=`). The first six rows show
   by default; severity chips with counts filter the list. The app bar also carries a badge on every page
   with the critical count, or the warning count when there are no criticals; info items are never badged.

   Three further node-level tabs read the same data differently (all fed by the cluster stream, no new
   endpoints except the history one): "Bullets" — per node and resource one bar of live usage with a tick at
   the sum of requests and a hollow marker at the sum of limits, all on one scale whose right end is the
   node's capacity (dashed when limits exceed it), so "full because of what is promised" and "full because
   of what is used" look different; "Lanes" — the same three numbers as separate requests/usage/limits lanes;
   and "Over time" — a node × hour heat grid for the last 24 h of memory or CPU, built client-side from
   `GET /api/v1/history/nodes/{name}` (one call per node, on open and on "Reload", not on every SSE push),
   shaded by the hour's average share of capacity with amber for hours at or above 90%. Hours without
   samples are hatched, never drawn as zero; with no Prometheus the tab says so.
2. **Node Drilldown** (`/nodes/:name`) — entered via card click with a shared-element/morph transition
   (not a hard route reload) so the node card visually expands into the detail header. Two sections:
   - "Wild West" list — pods missing request/limit, chips per missing dimension.
   - Workload list grouped by namespace → controller (Deployment/StatefulSet/DaemonSet/bare Pod), filterable
     by name, namespace, and misconfiguration/pressure state via a dropdown multi-select (kept out of the
     main row once the filter set grew past what fits on one line). Each row shows, per resource, a tiny
     "share of node" pie (this pod's own requested CPU/memory as a percentage of every pod's requests summed
     across the node) followed by the usage/request ratio bar; the bar's track is split at the
     request/effective-ceiling marker, gray to its left and a faint red "danger zone" tint from the marker to
     100%. Rows expand into the Pod Detail Panel (§7.1.1).
3. **Workloads** (`/workloads`, "Workloads" tab) — the same namespace → controller grouped, filterable pod
   list as the Node Drilldown, but cluster-wide across every node at once instead of scoped to one. Each
   row's pie is scoped to the whole cluster instead of one node — this pod's requests as a percentage of
   every pod's requests summed cluster-wide. Each row additionally has a right-aligned button to jump to the
   node it's scheduled on. The Namespace Drilldown (linked from a Namespaces list, not detailed separately
   here) reuses the same row, scoping its pie to that namespace's own total requests instead.

Above the filterable pod list, both the Node Drilldown and Workloads views (and the Namespace Drilldown)
share a resource-visualization card with five tabs: "By workload" (treemap), "Bars" (stacked distribution
bars), "Distribution", and the two sizing tabs "Request tiles" and "Fit map" (described below the
Distribution paragraph). "Distribution" is a honeycomb with one hexagon per pod, oldest-created first, colored by how close
usage sits to that pod's own request/limit ceiling using the same healthy/warning/critical severity scale as
elsewhere. Unlike the other two tabs (and every pod count/pressure total in the app), Distribution
deliberately also shows pods the rest of the app excludes: a pod whose own Ready condition is false renders
gray, and a pod that's no longer live — deleted from the cluster, or terminally completed (e.g. a finished Job
pod) — keeps rendering, darker gray, for `k8swatch.DeadPodGracePeriod` (60s) after it stopped being live,
before disappearing. That grace period is deliberately app-level and short regardless of how long Kubernetes
itself keeps the object around (GC, `successfulJobsHistoryLimit`, etc.) — a deleted pod's tombstone entry is
actually removed from the store once it elapses (`k8swatch.Store.PruneDeleted`), while a terminal-but-still-
present pod is instead filtered out of just the Distribution builders by age (`withinDeadPodGracePeriod`,
`internal/api/compute.go`) without touching the store, since it's still a real object the informer will just
re-add on its next resync anyway. Either way, the honeycomb never floods with dead pods just because
Kubernetes hasn't cleaned them up yet. This is why Distribution is fed by its own dedicated SSE topic (§6.2)
rather than the same stream the pod list/treemap/bars use — those must keep excluding not-Ready/dead pods
from every count and total, so the two paths diverge at the source instead of filtering client-side. Clicking
a hexagon filters the pod list below to that pod, same as clicking a workload cell in the other two tabs.

The sizing tabs answer "are these pods sized right?" on memory, from data already on the pod stream
(`containers[].requestsMem/limitsMem`, `maxUsageMem` falling back to `usageMem`; the helpers are pure
functions in `frontend/src/utils/sizing.ts`). They never raise a pressure state of their own — OOM-Risk and
the rest stay the backend's (§9) — they only shade by the ratios below, so a pod's colour here can differ
from its live OOM-Risk chip. Like the treemap they cover every pod in scope regardless of the list filters
(kube-system included), and clicking a pod filters the list below.
- **Request tiles** — per node, its largest pods (by the larger of request and peak) as tiles sized by that
  value and coloured by peak ÷ request: green up to 1×, amber up to 2×, red above 2×; hatched when the pod
  has no memory request or no usage figure.
- **Fit map** — one dot per pod that has a memory request and a limit on every container: x = peak ÷
  request, y = peak ÷ limit, both log-scaled 0.01×–10×, dot size = request. Reference lines at 0.5× and 2×
  of request and at 90% of the limit (the backend's default OOM-Risk threshold, shown for orientation
  only). Pods with no request, or without a limit on every container (a partial sum would understate the
  ceiling), cannot be placed and are listed beside the plot.
4. **Role Management** (`/admin/users`, admin-only) — table of OIDC users with role dropdown; the
   first-ever admin promotion flow (using the bootstrap token) is a distinct, clearly-labeled one-time
   screen, not mixed into routine role editing.
5. **Alert Settings** (`/admin/alerts`, admin-only) — threshold sliders, webhook URL management (write-only
   once saved — displayed masked), "send test alert" button.
6. **Login** (`/login`) — OIDC provider button(s); no local username/password.

#### 7.1.1 Pod Detail Panel

Shown inside an expanded pod row on both the Node Drilldown and Workloads views (one shared component, so
the two never drift apart). Left-side vertical tabs:

- **Charts** — a concentric ring gauge per resource (Grafana's "Kubernetes Compute Resources" panel style):
  one full-circle ring each for Usage, Requests, Limits, and historical Max (see below), all scaled to the
  same maximum so relative size is comparable, with a legend beside the rings on wide viewports and below
  them on narrow ones. Rings for a value that isn't configured (e.g. no limit set) are simply omitted. Usage
  reads critical-red instead of its usual color when OOM-Risk/Throttling-Risk is set; Max always renders in
  a toned-down red so it reads as a reference, not a live status.
- **Analysis** — not fetched until an explicit "Analyse" button is clicked, since it drives a Prometheus
  range query over up to 30 days per pod rather than the always-on live path. The query pools history across
  the pod's currently-alive siblings too — every other pod sharing its owning Deployment/StatefulSet/DaemonSet
  (`k8swatch.Store.PodsByController`, `continuityControllerKinds` — deliberately not ReplicaSet, whose pods
  are only one single, ephemeral rollout generation, or Job/CronJob, a finite run rather than a continuously
  running workload) — not just the one pod being analyzed: `promclient.PodGroupCPUUsageRange`/
  `PodGroupMemoryUsageRange` query each sibling as its own series (`sum by (pod)`) and merge them into one
  timeline by timestamp, picking arbitrarily whichever pod has a sample at a given point rather than summing
  concurrent usage. A pod that's only lived a short time (a fresh Deployment rollout, a recently-rescheduled
  pod) usually has little Prometheus history of its own; this gives the Analysis tab a much fuller picture of
  how the workload actually behaves. Once run, shows: a usage history chart per resource (with dashed
  request/limit reference lines, plus a dashed red-ish reference line for the series' own observed max); a
  stats table (avg/median/min/max/p90 against the current request/limit); the derived recommendation with a
  plain-language rationale (§9.1); Wasteful/Under-provisioned chips; and an "Export raw data for AI" button
  that downloads the fetched analysis (raw samples, stats, and recommendation) plus the pod's spec and a short
  description of the app as a JSON file, so a user can feed it to a local AI assistant without that assistant
  ever touching the cluster itself.
- **Details** — fetched automatically the first time this tab is shown (a couple of cheap dynamic-client
  `Get`s, not a Prometheus query, so unlike Analysis there's no reason to gate it behind a button). Top
  tabs switch between the pod's own manifest and its owning controller's manifest — Deployment/StatefulSet/
  DaemonSet/Job/CronJob directly, or a ReplicaSet resolved one hop further to its owning Deployment
  (`handlePodManifest`'s `resolveReplicaSetOwner`, a live `Get` rather than trusting
  `k8swatch.ControllerRef`'s in-memory (and timing-dependent) resolution — the Details tab always wants the
  Deployment, never a bare ReplicaSet) — each rendered as a collapsible, syntax-highlighted YAML tree
  (expanded one level deep by default). Alongside — beside on wide viewports, stacked below on narrow ones —
  an info panel always reflects the pod itself regardless of which manifest tab is active: team chip(s) (see
  below) on top, then age, how long it's actually been running (from `status.startTime`, distinct from
  age's `metadata.creationTimestamp` — the gap between the two is scheduling/image-pull delay), phase, QoS
  class, node, each container's configured requests/limits, per-container restart counts, termination/crash
  detail (OOMKilled reason, exit code, `CrashLoopBackOff`-style waiting reasons) when present, and pod
  conditions. Any field absent from the manifest is omitted rather than shown empty.

Team attribution: `PodDTO.teams` (backend `extractTeams`, `internal/api/dto.go`) collects the distinct values
of every pod label whose key contains "team" (case-insensitive — covers plain `team` as well as prefixed
conventions like `app.kubernetes.io/team` or `owning-team`), deduplicated and sorted. Shown as chips both at
the end of the collapsed pod row (next to the expansion chevron) and atop the Details tab's info panel — one
computation, both places, rather than the frontend re-deriving it from the fetched manifest.

Pod historical max (backing the Max bar/line above): the backend tracks each pod's peak CPU/memory usage
in-memory for as long as it's been observed (`usagecache.Cache`), updated on every metrics-server poll.
At startup, before the first poll, it's seeded once from Prometheus's `max_over_time` over the last 30 days
(one bulk query per resource, not one per pod, keyed by exact pod name). The same sibling-pooling idea as the
Analysis tab applies here too: every pod is then seeded with the highest max across its whole controller
group (`cmd/driller/main.go`'s `seedUsageMaxFromProm`), not just its own — a freshly-restarted pod otherwise
starts from a misleadingly low "max" that really just means "hasn't lived long," when its still-alive
siblings' history says otherwise. Pods Prometheus has no data for at all — or when Prometheus isn't
configured — simply bootstrap their max from their own first live-polled usage instead.

### 7.2 Visual language

- Dark theme is default; light/dark toggle persisted client-side (and ideally synced to OS
  `prefers-color-scheme` on first visit).
- Color semantics are consistent across the whole app: a shared severity scale (healthy → watch → warning →
  critical) maps to the same colors everywhere a pressure state appears — node card border, pod chip,
  progress-bar fill — so users learn the palette once. Bright orange/red reserved specifically for the
  "Wild West" (missing config) flag per the brief, kept visually distinct from the OOM/Throttling severity
  colors so "misconfigured" and "under pressure" are never confused at a glance.
- All live-updating numbers animate on change (no re-render jump) so the "reactive" feel promised by the
  SSE architecture is visible, not just structurally true.
- Fully responsive grid (node cards reflow, not just shrink, on narrow viewports); no fixed desktop-only
  breakpoint.

### 7.3 Realtime client

A single `EventSource`-based composable per open view manages subscribe/reconnect (with backoff) and
applies incoming patches to local reactive state; a persistent small connection-status indicator in the
header reflects `live` / `reconnecting` / `disconnected` so users always know whether what they're looking
at is current.

## 8. Kubernetes / Helm

### 8.1 Chart shape

```
charts/k8s-driller/
  Chart.yaml
  values.yaml
  templates/
    deployment.yaml
    service.yaml
    serviceaccount.yaml
    clusterrole.yaml
    clusterrolebinding.yaml
    ingress.yaml                  # rendered only if .Values.ingress.type == nginx
    httproute.yaml                # rendered only if .Values.ingress.type == gateway-api
    poddisruptionbudget.yaml      # optional
    networkpolicy.yaml            # optional, default-deny except k8s API + DNS + Prometheus/webhook targets
  crds/
    driller.dev_drilleruserroles.yaml     # DrillerUserRole CRD
    driller.dev_drilleralertconfigs.yaml  # DrillerAlertConfig CRD
```

CRDs live in the chart's top-level `crds/` directory rather than under `templates/`, per Helm's own convention for
CRDs: installed before every other template, never templated, and never modified on `helm upgrade` (avoids Helm
silently clobbering a CRD another tool also manages). Renderers that bypass `helm install` (`helm template`,
kustomize `helmCharts`, Argo CD) must opt in with `--include-crds` / `includeCRDs: true`.

### 8.2 RBAC (ClusterRole, read-only + one documented, opt-out exception)

```yaml
# ClusterRole
rules:
  - apiGroups: [""]
    resources: ["nodes", "pods", "namespaces"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets", "statefulsets", "daemonsets"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["batch"]
    resources: ["jobs", "cronjobs"]
    verbs: ["get", "list", "watch"]   # owning controllers of Job/CronJob-managed pods (Pod Detail Details tab)
  - apiGroups: ["metrics.k8s.io"]
    resources: ["nodes", "pods"]
    verbs: ["get", "list"]
  - apiGroups: ["driller.dev"]
    resources: ["drilleruserroles", "drilleralertconfigs"]
    verbs: ["get", "list", "watch", "create", "update", "patch"]   # own CRDs only

# namespaced Role, bound only in the app's own namespace
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    verbs: ["get"]                # always: webhook secretRefs (§5.2), reading back its own runtime secrets
    # + "create" only when sessionSigningKey.autoGenerate or adminBootstrapToken.autoGenerate is true (both
    # default true) — see §4.2 for why this exists and how to opt out.
```

No verbs are ever granted on workloads beyond read — this list is the enforcement point backing the
read-only guarantee in §4.2, aside from the single documented `secrets: create` exception above.

### 8.3 Ingress genericness

`values.yaml` exposes:

```yaml
ingress:
  type: gateway-api | nginx | none   # default gateway-api; nginx is the fallback
  host: driller.example.com
  tls:
    enabled: true
    secretName: ""
  nginx:
    className: nginx
    annotations: {}
  gatewayApi:
    gatewayName: default-gateway
    gatewayNamespace: envoy-gateway-system
    sectionName: https
    annotations: {}
```

`ingress.yaml` renders a standard `networking.k8s.io/v1` Ingress (className-based, not the deprecated
annotation-only form) when `type: nginx`; `httproute.yaml` renders a `gateway.networking.k8s.io/v1`
`HTTPRoute` attaching to an existing Gateway when `type: gateway-api`. Only one is ever rendered. TLS
termination assumed to be handled by the ingress/gateway layer, not the app itself.

### 8.4 Other values of note

```yaml
oidc:
  issuerUrl: ""
  clientId: ""          # ignored if clientIdRef.name is set — for a client ID that also lives in a Secret
  clientIdRef: {name: "", key: ""}
  clientSecretRef: {name: "", key: ""}
  redirectUrl: ""
adminBootstrapToken:
  autoGenerate: true      # if false, the app requires secretRef to already exist — see §4.2
  secretRef: {name: "", key: "token"}
sessionSigningKey:
  autoGenerate: true      # same pattern, for the signed-session-cookie key
  secretRef: {name: "", key: "key"}
prometheus:
  enabled: false
  baseUrl: ""             # e.g. http://prometheus-server.monitoring:9090
metricsPoll:
  intervalSeconds: 15
recommendation:
  lookbackHours: 24
  cpuLimitMultiplier: 2.0
  memLimitMultiplier: 1.5
  wastefulThresholdPct: 70
resources: {...}           # the app's own request/limit — dogfooding, should itself never be "Wild West"
replicaCount: 1             # single replica; SSE hub state is in-memory, so no leader election / HA story for v1
```

Single-replica note: because SSE fan-out and computed state live in one process's memory, running >1
replica today would give clients inconsistent views depending on which pod they land on. This is an
accepted v1 limitation, not an oversight — call out explicitly rather than silently support multi-replica
with broken behavior.

## 9. Pressure & Recommendation Calculations (precise definitions)

Every per-node calculation below sums over that node's **active** pods only — `Pending` and `Running`, not
`Succeeded`/`Failed`. A terminal pod (a finished Job/CronJob run, most commonly) may still exist as an
object until garbage collected, but the kubelet has already released whatever it was holding — counting it
would inflate every allocation total, `PodCount`, and the drilldown pod list with pods that aren't actually
there anymore. `Pending` is deliberately included: a pod holds its resource reservation from the moment
it's scheduled/bound to a node, before its containers start, so excluding it would understate allocation
exactly when it matters most — a burst of pods being scheduled at once. (`internal/api/compute.go`'s
`activePods`.)

- **Node allocation %** = `Σ(pod requests on node) / node allocatable capacity`, computed separately for
  limits.
- **Overcommit** = `Σ(pod limits on node) > node allocatable capacity` (per resource, CPU and Memory
  evaluated independently; a node can be CPU-overcommitted, Mem-overcommitted, both, or neither).
- **Wild-West** = pod has ≥1 container missing `resources.requests.cpu`, `requests.memory`, `limits.cpu`,
  or `limits.memory` — each missing dimension flagged individually, not collapsed into one generic
  "misconfigured" tag.
- **High allocation** (`frontend/src/composables/usePodFilters.ts`, client-side — no Prometheus or node
  capacity involved) = a pod's own configured request or limit (the larger of the two, per resource) clears
  50 cores CPU or 50GiB memory. This is independent of node capacity/live usage and of Wild-West (a
  present-but-implausible value, not a missing one); it exists to catch an extra zero or a copy-pasted
  placeholder in the YAML, which the other pressure states wouldn't flag since a request that high is
  neither "missing" nor (yet) "over capacity". Shown as a chip naming the actual value and how many times
  the threshold it clears.
- **OOM-Risk** = live memory usage (from metrics-server) `> 90%` of the container's memory **limit**. Not
  computable (and not shown, rather than shown as false) if no memory limit is set — that pod is Wild-West
  instead.
- **Throttling-Risk** = live CPU usage sampled at the poll interval sustained `≥ 95%` of the CPU **limit**
  for at least 3 consecutive polls (default ~45s at 15s interval) — avoids flagging a single momentary
  spike as throttling.
- **Wasteful** = requires Prometheus: `p95(usage_24h) < (1 - wastefulThresholdPct%) × configured request`
  (default threshold 70%, i.e. request is more than ~3.3x the observed p95 usage). Only evaluated for pods
  with an explicit request set (Wild-West pods aren't "wasteful", they're unconfigured).
- **Recommended request** = `p95(usage_24h)` with a small headroom floor (configurable, default +10%) to
  avoid recommending exactly the observed ceiling.
- **Recommended limit** = `recommended request × cpuLimitMultiplier` (CPU, default 2.0) or
  `× memLimitMultiplier` (Memory, default 1.5) — asymmetric because CPU limits are throttling (safe to set
  loose) while memory limits are OOM-kill (kept tighter), per standard K8s sizing guidance.

All constants above are Helm-configurable (§8.4), not hardcoded, since "sensible defaults" vary by
workload profile across clusters.

### 9.2 Needs-attention ranking

`internal/api/attention.go` (`deriveAttention`) is a pure function over the same `ClusterSummaryDTO` and
`PodDTO`s the node cards and pod chips are built from. It adds **no pressure formula of its own**: every
item is an existing flag or threshold from this section (node Health, OOM-Risk, Throttling-Risk,
Overcommit, Wild-West), so the list can never disagree with the rest of the UI. It only orders them, and is
published on the `attention` SSE topic by every `Recompute`.

Order: **severity** first (critical → warning → info); then the **rule's priority** within the severity
(rules that threaten a whole node outrank ones that threaten a single pod); then **magnitude** (how far past
its threshold, worst first); then ID, so the order is stable between recomputes.

| Severity | Rule (priority) | Condition |
|---|---|---|
| critical | Node not Ready (100) | `!ready`. Suppresses every other item for that node: its metrics are stale |
| critical | Node memory pressure (90) | live memory `> 90%` of capacity (same threshold as the node Health label) |
| critical | Node CPU pressure (80) | live CPU `> 90%` of capacity |
| critical | Pod OOM-Risk (70) | the pod's OOM-Risk flag above; magnitude = usage ÷ summed memory limits |
| warning | Pod Throttling-Risk (55) | the pod's Throttling-Risk flag above |
| warning | Node memory overcommit (50) / CPU overcommit (40) | limits sum `>` allocatable; a warning, never critical, since it only bites if pods use their limits |
| warning | Node cordoned (20) | `unschedulable`: a deliberate operator action, listed so it is not forgotten |
| info | Node requests nearly full (30) | requested memory or CPU `≥ 90%` of allocatable: new pods may stay Pending |
| info | Namespace Wild-West (10) | one item per namespace, not per pod, naming up to three of its pods; magnitude = pod count |

Not ranked, deliberately: Wasteful (needs a Prometheus query per pod, and is a saving rather than a
risk) and pods that are merely not Ready (too noisy during a rollout).

### 9.1 Analysis tab recommendation (extended algorithm)

The `/recommendation` endpoint above (§6.1) is deliberately simple. The Analysis tab's `/analysis` endpoint
(`internal/analysis`) uses a more deliberate approach modeled on the Kubernetes Vertical Pod Autoscaler
recommender (kubernetes/autoscaler, vertical-pod-autoscaler/pkg/recommender): target a high usage
percentile rather than the mean, and — for memory specifically — recommend off the peak usage within each
aggregation interval rather than continuous samples. VPA maintains a continuously decayed histogram; this
endpoint instead recomputes from a Prometheus range query fetched on demand (up to 30 days, capped so the
query can't fan out unbounded), so it trades VPA's exponential decay for a coefficient-of-variation-weighted
blend of mean and p90:

- **Stats** (`analysis.Compute`) — mean, median, min, max, p90/p95/p99, standard deviation, and the
  coefficient of variation `CV = stddev / mean` (0 = perfectly flat; above ~0.5 = bursty or bimodal, e.g.
  long idle stretches plus real active periods).
- **Request target** = `mean + weight × (p90 - mean)`, where `weight = clamp(CV × 2, 0, 1)`. A flat series
  (CV≈0) recommends close to the mean; a bursty/bimodal one leans toward p90 instead of being dragged down
  by idle troughs — "lean toward the higher ground, not just the average" is a direct consequence of this
  formula, not a special case. The configured `recommendationHeadroomPct` floor is then added on top (1.5×
  that floor for memory, since under-provisioning it risks an OOM-kill — unrecoverable — where CPU
  under-provisioning only causes recoverable throttling).
- **Memory uses peak-bucketed stats, not raw samples**: usage is first collapsed to one value per bucket
  (24h normally, 1h when there's under 2 days of history) — the maximum observed within it — before the
  Stats/target math above runs. Continuous memory samples would dilute a real active-period plateau with
  idle troughs; VPA solves the same problem by building its memory histogram from one peak sample per
  aggregation interval instead of continuous usage. CPU is not peak-bucketed — it's compressible and
  naturally noisy, so a percentile of continuous samples already captures burstiness (VPA doesn't
  peak-bucket CPU either).
- **Limit** = `request × limitMultiplier`, raised if needed to cover the single worst observed value — p99
  (×1.05) for CPU, the raw peak (×1.05) for memory — so a rare sharp burst or the one worst day still fits
  under the limit even if the multiplier alone wouldn't cover it.
- Recommendations are floored at 1 (millicore or byte) whenever the true target is positive but sub-1,
  rather than truncating to a misleading "0" for a near-idle container.
- Every recommendation carries a plain-language `rationale` string naming the CV and which end of the
  mean/p90 blend it landed near, so the number is explainable rather than a black box.

## 10. Non-Functional Requirements

- **Scale target (v1):** comfortably handle clusters up to ~500 nodes / ~5,000 pods with sub-second SSE
  patch propagation on a single replica; beyond that is explicitly out of scope until a documented need
  arises (avoid speculative horizontal-scaling work now).
- **Security:** read-only RBAC (§8.2/§4.2); OIDC for all human login; admin bootstrap token single-purpose
  and rotatable; webhook URLs stored only as Secret references, never inline in CRDs or logs; SSE and REST
  both behind the same session auth (no separate unauthenticated metrics endpoint).
- **Resilience:** SSE clients auto-reconnect with backoff and resync via a fresh snapshot; a metrics-server
  or Prometheus outage degrades the relevant features (live usage bars / recommendations respectively) to a
  clear "unavailable" state rather than crashing or showing stale data silently.
- **Observability of the app itself:** the backend exposes its own `/metrics` (Prometheus format) for
  operators to monitor k8s-driller's own health — informer sync status, SSE client count, alert dispatch
  success/failure counts.
- **Testing strategy:** the pressure/recommendation engine (§9) is pure functions over plain data
  (node/pod specs + usage + optional history) — unit-tested exhaustively against the documented formulas
  and their edge cases (missing limits, no Prometheus, single-sample history), independent of any live
  cluster. Handler/API and CRD-store code get integration tests against a fake clientset/`envtest`; the
  frontend's severity-color mapping and SSE-patch reducer get component tests so the "one palette,
  everywhere" guarantee in §7.2 doesn't silently drift.

## 11. Optional Complementary Integrations (opt-in, disabled by default)

Two read-only, additive integrations surfaced by looking at adjacent tools in this space. Both fit the
existing constraints (no writes, no new *required* dependency) and are off by default behind their own
Helm value — never a dependency of the core pressure/audit views, and hidden (not shown as an error) when
disabled or unreachable.

- **VPA recommendation read (`integrations.vpa.enabled`)** — Tools like Fairwinds Goldilocks run the
  Kubernetes Vertical Pod Autoscaler in "recommendation mode" per workload and dashboard its output. If VPA
  CRDs (`autoscaling.k8s.io/v1` `VerticalPodAutoscaler`) already exist in-cluster, k8s-driller can read
  their `.status.recommendation` and show it next to its own Prometheus-derived recommendation (§9) in the
  Delta Visualizer, as a cross-check. k8s-driller never creates, updates, or deletes VPA objects — reading
  `verticalpodautoscalers` (`get`/`list`/`watch`) is the only RBAC addition required.
- **Cost-of-waste overlay (`integrations.opencost.enabled`)** — If an OpenCost instance is reachable (it
  computes Kubernetes cost allocation from Prometheus + cloud billing APIs and exposes a query API),
  k8s-driller can annotate "Wasteful" pods and overcommitted nodes with an estimated $/month figure, turning
  "this pod requests 3x its p95 usage" into "...costing ~$14/mo more than needed." This is a plain HTTP
  read against OpenCost's own API — k8s-driller never touches cloud billing credentials directly.

## 12. Open Items Deferred Past v1 (explicitly out of scope, revisit later if requested)

- Multi-cluster management from one instance.
- Namespace-scoped viewer permissions.
- Pod log streaming and exec-into-pod (would reintroduce a WebSocket/bidirectional need dropped in v1).
- Any write/remediation action (patch, cordon, drain, scale, restart, delete).
- High-availability / multi-replica backend (would need to move SSE state out of process memory, e.g. to a
  shared pub/sub — not justified for v1's stated scale).
- Cost estimation / chargeback.
