# Changelog

## [2.17.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.17.0...v2.17.1) (2026-12-29)


### Bug Fixes

* log webhook alert delivery failures instead of discarding them ([573315a](https://github.com/TaliaMarine/k8s-driller/commit/573315ac17ecbfb5800af802af87a43759daaf36))
* log webhook alert delivery failures instead of discarding them ([81ee592](https://github.com/TaliaMarine/k8s-driller/commit/81ee5920c555ffec0ceee27a5cb4f5b941bc8cea))

## [2.17.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.16.4...v2.17.0) (2026-12-09)


### Features

* add sizing views and a ranked needs-attention panel ([bbca06e](https://github.com/TaliaMarine/k8s-driller/commit/bbca06ed344406cd666adf6779e69c2bf28cea70))

## [2.16.4](https://github.com/TaliaMarine/k8s-driller/compare/v2.16.3...v2.16.4) (2026-11-17)


### Bug Fixes

* honor DRILLER_PROMETHEUS_ENABLED=false ([8e75748](https://github.com/TaliaMarine/k8s-driller/commit/8e757486d98a88441e6d9e10c84f00a448f2bf35))

## [2.16.3](https://github.com/TaliaMarine/k8s-driller/compare/v2.16.2...v2.16.3) (2026-11-17)


### Bug Fixes

* default to Gateway API HTTPRoute and support public OIDC clients ([1c34494](https://github.com/TaliaMarine/k8s-driller/commit/1c3449465dbe404dfdd82bf308346b252d6178b6))

## [2.16.2](https://github.com/TaliaMarine/k8s-driller/compare/v2.16.1...v2.16.2) (2026-11-10)


### Bug Fixes

* **deps:** upgrade backend, frontend and GitHub Actions dependencies ([6039b03](https://github.com/TaliaMarine/k8s-driller/commit/6039b03b7e01608802d9b8b4bd3d066f839334e6))

## [2.16.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.16.0...v2.16.1) (2026-09-12)


### Bug Fixes

* serve index.html for unmatched paths so SPA deep links don't 404 ([5994b2b](https://github.com/TaliaMarine/k8s-driller/commit/5994b2bb1c4a0451dee3f264923a4b1e028ced0a))

## [2.16.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.15.1...v2.16.0) (2026-09-12)


### Features

* per-node distribution split, clickable filter chips, combined usage/max ring ([55e6ad7](https://github.com/TaliaMarine/k8s-driller/commit/55e6ad7edccdd399603470595f96eb4672458050))

## [2.15.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.15.0...v2.15.1) (2026-09-11)


### Bug Fixes

* restrict sibling-pooling to Deployment/StatefulSet/DaemonSet ([b72df3b](https://github.com/TaliaMarine/k8s-driller/commit/b72df3bf0f9ade09b748d7095f161c0b8ed06f2c))

## [2.15.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.14.2...v2.15.0) (2026-09-11)


### Features

* pool sibling pods' history for Analysis and startup max-seeding ([bb023ed](https://github.com/TaliaMarine/k8s-driller/commit/bb023edd46f677d70a99ab446ca24c6fbe5cd704))

## [2.14.2](https://github.com/TaliaMarine/k8s-driller/compare/v2.14.1...v2.14.2) (2026-09-11)


### Bug Fixes

* deadlock in upsertPod for every ReplicaSet-owned (Deployment) pod ([bc5b6f4](https://github.com/TaliaMarine/k8s-driller/commit/bc5b6f453b988489c5ae151425d4367059cb18cb))

## [2.14.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.14.0...v2.14.1) (2026-09-11)


### Bug Fixes

* cap terminal (dead) pods in Distribution to the same 60s grace period ([3abbe30](https://github.com/TaliaMarine/k8s-driller/commit/3abbe3016d2c6a59fc1074b4c4485bdd15b8083a))

## [2.14.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.13.0...v2.14.0) (2026-09-11)


### Features

* add a By Node/Bars/Distribution panel to the Nodes dashboard ([0a4ee78](https://github.com/TaliaMarine/k8s-driller/commit/0a4ee7865cb6703cf101e30ad819f38152510f30))
* order Distribution honeycomb by pod age, gray not-Ready/deleted pods ([867659b](https://github.com/TaliaMarine/k8s-driller/commit/867659b498883a0be002ffbff238e585ed28dbcf))
* show per-container resources and team labels in pod Details/row ([892cec6](https://github.com/TaliaMarine/k8s-driller/commit/892cec6742828e33b1e5b77ff36c5cd96e57e9d8))


### Bug Fixes

* lay out the CPU/Memory ring gauges side by side by default ([7b179b3](https://github.com/TaliaMarine/k8s-driller/commit/7b179b34fbb01b8fe148293dd3225906d5365a47))
* round formatCpu's sub-1000m branch instead of interpolating it raw ([92b1e63](https://github.com/TaliaMarine/k8s-driller/commit/92b1e63d1ebf07bdceb87d55de5a16837eded7ae))

## [2.13.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.12.0...v2.13.0) (2026-09-11)


### Features

* switch pod Charts tab to concentric ring gauges, pies to requests share ([4b05c5e](https://github.com/TaliaMarine/k8s-driller/commit/4b05c5e40adb73ba69b19b2277bfb18a0c5c6d86))

## [2.12.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.11.2...v2.12.0) (2026-09-11)


### Features

* add a per-pod honeycomb Distribution tab to the resource views ([af69971](https://github.com/TaliaMarine/k8s-driller/commit/af69971d4ca337e6b93dcec9da679dd6bfc276ad))

## [2.11.2](https://github.com/TaliaMarine/k8s-driller/compare/v2.11.1...v2.11.2) (2026-09-11)


### Bug Fixes

* group the CPU/Memory share pies side by side and enlarge them ([88d1eba](https://github.com/TaliaMarine/k8s-driller/commit/88d1eba0f51aed79b0e05f18a341dd69c6084e7c))

## [2.11.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.11.0...v2.11.1) (2026-09-11)


### Bug Fixes

* don't block startup on the Prometheus max-seeding query ([c45c735](https://github.com/TaliaMarine/k8s-driller/commit/c45c735767513a960c0a73e719b4e0937472f199))

## [2.11.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.10.0...v2.11.0) (2026-09-11)


### Features

* add pod share pie, danger-zone bars, historical max tracking, and a manifest Details tab ([f64ec17](https://github.com/TaliaMarine/k8s-driller/commit/f64ec17172b9a34134ab7e3a71a759f643351966))

## [2.10.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.9.0...v2.10.0) (2026-09-08)


### Features

* keep per-workload boxes visible past capacity and make bars clickable ([2966b3b](https://github.com/TaliaMarine/k8s-driller/commit/2966b3b9d0cdb55de6b597e952721fd6ba0e54a5))

## [2.9.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.8.0...v2.9.0) (2026-09-08)


### Features

* add treemap views for resource usage by workload/namespace ([a8b02a7](https://github.com/TaliaMarine/k8s-driller/commit/a8b02a71f8c738f032249d549899275f1c761a55))

## [2.8.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.7.0...v2.8.0) (2026-09-05)


### Features

* add Namespaces page and cluster/namespace-wide usage visualizations ([504b503](https://github.com/TaliaMarine/k8s-driller/commit/504b503467a0c38c51415dcd03e44e39844e2096))

## [2.7.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.6.0...v2.7.0) (2026-09-05)


### Features

* add kube-system visibility toggle to pod lists ([703020a](https://github.com/TaliaMarine/k8s-driller/commit/703020a8852e9902e63a996b73d48733a6be2229))
* rework node card resource bars, drop colored border and overcommit alert ([8159c03](https://github.com/TaliaMarine/k8s-driller/commit/8159c031c0b4f0bd34849d46349fceadbf9ab5c1))

## [2.6.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.5.2...v2.6.0) (2026-09-05)


### Features

* show Unschedulable instead of Healthy for cordoned nodes ([aa71478](https://github.com/TaliaMarine/k8s-driller/commit/aa71478b67c3c7913ba5547e4c31426944aa38f5))

## [2.5.2](https://github.com/TaliaMarine/k8s-driller/compare/v2.5.1...v2.5.2) (2026-09-05)


### Bug Fixes

* usage bar coloring/icons, node-link grouping, merged missing chips ([9abeccb](https://github.com/TaliaMarine/k8s-driller/commit/9abeccb49a6bc0ac5094aeb93a19ca56de1d417e))

## [2.5.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.5.0...v2.5.1) (2026-09-05)


### Bug Fixes

* NotReady node health, plateau-aware recommendations, reworked pod usage bars ([6846f4b](https://github.com/TaliaMarine/k8s-driller/commit/6846f4b3c8a253a65b560dc652a20861dbd51299))

## [2.5.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.4.1...v2.5.0) (2026-09-04)


### Features

* add cluster-wide Workloads view, pod history analysis, and AI export ([2f1a5c6](https://github.com/TaliaMarine/k8s-driller/commit/2f1a5c604ac9318bc89a84af5269e90252b2c64c))
* add drill-bit favicon ([91bb3f9](https://github.com/TaliaMarine/k8s-driller/commit/91bb3f9ff7ef9096c958865f024fa65f15233881))
* flag pods with implausibly high CPU/memory requests or limits ([e4c46f5](https://github.com/TaliaMarine/k8s-driller/commit/e4c46f57e72f43a24d942841af280a16df415e3f))

## [2.4.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.4.0...v2.4.1) (2026-09-04)


### Bug Fixes

* soften node severity signals, add filter dropdown and over-requests count ([5739b0a](https://github.com/TaliaMarine/k8s-driller/commit/5739b0a58027a5545c3acc887599515150553cf9))

## [2.4.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.3.0...v2.4.0) (2026-09-04)


### Features

* user menu with display name and profile dialog, home nav from anywhere ([7329392](https://github.com/TaliaMarine/k8s-driller/commit/7329392ea4b1d480d46db3e6d58b9fdab1a1db6b))

## [2.3.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.2.1...v2.3.0) (2026-09-04)


### Features

* per-pod usage/request mini bars, node-wide over-request stat ([8a52693](https://github.com/TaliaMarine/k8s-driller/commit/8a526930d1e997855f7fc56bf022dd5dc107911a))


### Bug Fixes

* set HTTPRoute fields the Gateway API CRD schema server-defaults ([3187c7f](https://github.com/TaliaMarine/k8s-driller/commit/3187c7f5c450829718bb19d2278ebbc93bb2ca94))

## [2.2.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.2.0...v2.2.1) (2026-09-04)


### Bug Fixes

* distinguish requests/limits colors, add a third usage row to the chart ([9dd0be1](https://github.com/TaliaMarine/k8s-driller/commit/9dd0be16a432183782a8b9dcab4550f214c2422e))
* exclude terminal (Succeeded/Failed) pods from node calculations ([0b2e526](https://github.com/TaliaMarine/k8s-driller/commit/0b2e526a26a01d775ec88fa60b38bca292a392e9))

## [2.2.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.1.3...v2.2.0) (2026-09-04)


### Features

* support oidc.clientIdRef, so client ID can come from a Secret too ([fd6b98c](https://github.com/TaliaMarine/k8s-driller/commit/fd6b98cfcb3fc801ff8052af2373e96676616855))

## [2.1.3](https://github.com/TaliaMarine/k8s-driller/compare/v2.1.2...v2.1.3) (2026-09-04)


### Bug Fixes

* eliminate an OIDC-login outage and make the chart GitOps-safe ([fb1c12f](https://github.com/TaliaMarine/k8s-driller/commit/fb1c12f7ed90438f2449eca7f7a78c8090554902))

## [2.1.2](https://github.com/TaliaMarine/k8s-driller/compare/v2.1.1...v2.1.2) (2026-09-02)


### Bug Fixes

* stable ordering, instant SSE snapshots, and a real node-drilldown UX pass ([dd4647d](https://github.com/TaliaMarine/k8s-driller/commit/dd4647d98870677d899f93a9d33d37fa8de9d1f1))

## [2.1.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.1.0...v2.1.1) (2026-09-02)


### Bug Fixes

* use numeric USER in Dockerfile so kubelet can verify non-root ([cf0f8e3](https://github.com/TaliaMarine/k8s-driller/commit/cf0f8e3881384b296a55736a3ae37997c80c6c9c))

## [2.1.0](https://github.com/TaliaMarine/k8s-driller/compare/v2.0.1...v2.1.0) (2026-09-02)


### Features

* publish the Helm chart as an OCI artifact alongside the image ([22df6fa](https://github.com/TaliaMarine/k8s-driller/commit/22df6fac9e1b3089643dc40a9c080fdc78d532c2))


### Bug Fixes

* bump remaining CI actions off deprecated Node.js 20 runtime ([27961fc](https://github.com/TaliaMarine/k8s-driller/commit/27961fc6f2b1cc80721345dce66096ded9120eed))

## [2.0.1](https://github.com/TaliaMarine/k8s-driller/compare/v2.0.0...v2.0.1) (2026-09-02)


### Bug Fixes

* rename CRD group off the reserved driller.k8s.io suffix ([785ff5f](https://github.com/TaliaMarine/k8s-driller/commit/785ff5fa4f2053de69108d53c12ef502079f366b))

## [2.0.0](https://github.com/TaliaMarine/k8s-driller/compare/v1.0.0...v2.0.0) (2026-09-02)


### ⚠ BREAKING CHANGES

* cut the first versioned release

### Features

* add release-please and version the chart/image off real releases ([dc5fa74](https://github.com/TaliaMarine/k8s-driller/commit/dc5fa747d389b5b3eb2ad06ba8fa5078c9d0a03e))
* cut the first versioned release ([12392c1](https://github.com/TaliaMarine/k8s-driller/commit/12392c1aed571b00fa014554299a99268f3ab1bd))


### Bug Fixes

* correct ghcr image tags, published v1.0.0 as k8s-driller-v1.0.0 ([dcdadcc](https://github.com/TaliaMarine/k8s-driller/commit/dcdadccfbe250484e40ede109dbc303d99995b14))
* install pinact directly instead of via pinact-action ([ca51803](https://github.com/TaliaMarine/k8s-driller/commit/ca51803a1741c35c0bddbd78d1c626bb9a71245c))

## [1.0.0](https://github.com/TaliaMarine/k8s-driller/compare/k8s-driller-v0.1.0...k8s-driller-v1.0.0) (2026-09-02)


### ⚠ BREAKING CHANGES

* cut the first versioned release

### Features

* add release-please and version the chart/image off real releases ([dc5fa74](https://github.com/TaliaMarine/k8s-driller/commit/dc5fa747d389b5b3eb2ad06ba8fa5078c9d0a03e))
* cut the first versioned release ([12392c1](https://github.com/TaliaMarine/k8s-driller/commit/12392c1aed571b00fa014554299a99268f3ab1bd))
