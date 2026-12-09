package api

import (
	"fmt"
	"sort"
	"strings"
)

// Severity of one attention item. Same three-step scale the rest of the app
// uses (SPECS.md §7.2): critical is a problem happening right now, warning a
// risk or a degraded state, info a configuration smell worth knowing about.
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)

// Rule kinds, one per condition. The kind is part of the item ID and tells the
// frontend which icon/wording family to use.
const (
	KindNodeNotReady     = "node-not-ready"
	KindNodeMemPressure  = "node-mem-pressure"
	KindNodeCPUPressure  = "node-cpu-pressure"
	KindPodOOMRisk       = "pod-oom-risk"
	KindPodThrottling    = "pod-throttling-risk"
	KindOvercommitMem    = "node-overcommit-mem"
	KindOvercommitCPU    = "node-overcommit-cpu"
	KindNodeUnschedule   = "node-unschedulable"
	KindNodeRequestsFull = "node-requests-full"
	KindWildWest         = "namespace-wild-west"
)

// nodeRequestsFullPct is the share of a node's allocatable capacity that, once
// requested, leaves almost no room for the scheduler to place anything new.
const nodeRequestsFullPct = 90

// wildWestExamples is how many pod names a Wild-West item spells out before
// summarising the rest as a count.
const wildWestExamples = 3

// AttentionItemDTO is one thing that needs a human, already ranked: its
// position in AttentionDTO.Items is its importance.
type AttentionItemDTO struct {
	// ID is stable for the same condition on the same subject ("<kind>/<subject>"),
	// so the client can key rows on it across the recomputes that replace the list.
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Kind     string `json:"kind"`
	// SubjectKind is "node", "pod" or "namespace"; Subject is the node name,
	// "namespace/name" for a pod, or the namespace name.
	SubjectKind string `json:"subjectKind"`
	Subject     string `json:"subject"`
	// Node is the node a pod runs on, when the subject is a pod.
	Node  string `json:"node,omitempty"`
	Title string `json:"title"`
	Why   string `json:"why"`
}

// AttentionCounts tallies the items per severity (for badges and filters).
type AttentionCounts struct {
	Critical int `json:"critical"`
	Warning  int `json:"warning"`
	Info     int `json:"info"`
}

// AttentionDTO is the "attention" SSE topic payload: everything that needs a
// human, most important first.
type AttentionDTO struct {
	Items  []AttentionItemDTO `json:"items"`
	Counts AttentionCounts    `json:"counts"`
}

// rankedItem carries the sort keys alongside the item that is eventually sent.
type rankedItem struct {
	item AttentionItemDTO
	// priority orders rules within a severity: a rule whose breach affects
	// more than one workload, or is already hurting something, ranks higher.
	priority int
	// magnitude orders items of the same rule: how far past its threshold it is.
	magnitude float64
}

func severityRank(s string) int {
	switch s {
	case SeverityCritical:
		return 3
	case SeverityWarning:
		return 2
	case SeverityInfo:
		return 1
	}
	return 0
}

// deriveAttention turns the already-computed cluster summary and pod list into
// the ranked attention list. It is a pure function over those DTOs, and judges
// by the same flags and thresholds the node cards and pod chips use (node
// Health, OOM-Risk, Throttling-Risk, Overcommit, Wild-West — SPECS.md §9), so
// the list can never disagree with what the rest of the UI shows. It adds no
// new pressure formula; it only orders what is already known.
//
// Order: severity first (critical before warning before info); within a
// severity, rules that threaten a whole node before ones that threaten one pod
// (see each rule's priority); within a rule, the worst offender first. Ties
// break on ID so the order is stable between recomputes.
func deriveAttention(summary ClusterSummaryDTO, pods []PodDTO) AttentionDTO {
	var ranked []rankedItem
	add := func(severity, kind, subjectKind, subject, node, title, why string, priority int, magnitude float64) {
		ranked = append(ranked, rankedItem{
			item: AttentionItemDTO{
				ID:          kind + "/" + subject,
				Severity:    severity,
				Kind:        kind,
				SubjectKind: subjectKind,
				Subject:     subject,
				Node:        node,
				Title:       title,
				Why:         why,
			},
			priority:  priority,
			magnitude: magnitude,
		})
	}

	for _, n := range summary.Nodes {
		p := n.Pressure
		if !n.Ready {
			// A node that isn't Ready reports stale or absent metrics, so
			// nothing else about it is trustworthy (same short-circuit as
			// nodeHealth). Everything running on it is affected.
			add(SeverityCritical, KindNodeNotReady, "node", n.Name, "",
				fmt.Sprintf("Node %s is not Ready", n.Name),
				fmt.Sprintf("Its %d pods may be unreachable; its usage figures are stale and are left out of this list.", n.PodCount),
				100, float64(n.PodCount))
			continue
		}

		if p.LiveMemPct > nodeLivePressureThresholdPct {
			add(SeverityCritical, KindNodeMemPressure, "node", n.Name, "",
				fmt.Sprintf("Node %s is short of memory", n.Name),
				fmt.Sprintf("Live memory is at %.0f%% of capacity (above %d%%): pods risk eviction or OOM kills.", p.LiveMemPct, nodeLivePressureThresholdPct),
				90, p.LiveMemPct)
		}
		if p.LiveCPUPct > nodeLivePressureThresholdPct {
			add(SeverityCritical, KindNodeCPUPressure, "node", n.Name, "",
				fmt.Sprintf("Node %s is short of CPU", n.Name),
				fmt.Sprintf("Live CPU is at %.0f%% of capacity (above %d%%): pods on it are likely being throttled.", p.LiveCPUPct, nodeLivePressureThresholdPct),
				80, p.LiveCPUPct)
		}

		// Limits above capacity only matter if pods actually use them, so
		// overcommit is a warning, never critical (SPECS.md §7.2).
		if p.OvercommitMem {
			add(SeverityWarning, KindOvercommitMem, "node", n.Name, "",
				fmt.Sprintf("Node %s: memory limits exceed capacity", n.Name),
				fmt.Sprintf("Memory limits add up to %.0f%% of capacity; if pods use them, something gets OOM-killed.", p.LimitsMemPct),
				50, p.LimitsMemPct)
		}
		if p.OvercommitCPU {
			add(SeverityWarning, KindOvercommitCPU, "node", n.Name, "",
				fmt.Sprintf("Node %s: CPU limits exceed capacity", n.Name),
				fmt.Sprintf("CPU limits add up to %.0f%% of capacity; under load, pods will contend and throttle.", p.LimitsCPUPct),
				40, p.LimitsCPUPct)
		}
		if n.Unschedulable {
			// An operator's deliberate act (cordon/drain), so the lowest
			// warning: worth seeing so it is not forgotten.
			add(SeverityWarning, KindNodeUnschedule, "node", n.Name, "",
				fmt.Sprintf("Node %s is cordoned", n.Name),
				"It accepts no new pods until it is uncordoned.",
				20, 0)
		}

		// Requests close to capacity: the scheduler has nowhere left to put
		// new pods, whatever the live usage says.
		reqPct, reqRes := p.RequestsMemPct, "memory"
		if p.RequestsCPUPct > reqPct {
			reqPct, reqRes = p.RequestsCPUPct, "CPU"
		}
		if reqPct >= nodeRequestsFullPct {
			add(SeverityInfo, KindNodeRequestsFull, "node", n.Name, "",
				fmt.Sprintf("Node %s has almost no room left to schedule", n.Name),
				fmt.Sprintf("%.0f%% of its %s capacity is already requested, so new pods may stay Pending.", reqPct, reqRes),
				30, reqPct)
		}
	}

	wildWest := map[string][]string{} // namespace -> pod names
	for _, p := range pods {
		subject := p.Namespace + "/" + p.Name
		if p.OOMRisk {
			var limit int64
			for _, c := range p.Containers {
				if c.LimitsMem != nil {
					limit += *c.LimitsMem
				}
			}
			share := 0.0
			if limit > 0 {
				share = float64(p.UsageMem) / float64(limit) * 100
			}
			add(SeverityCritical, KindPodOOMRisk, "pod", subject, p.NodeName,
				fmt.Sprintf("Pod %s is close to its memory limit", subject),
				fmt.Sprintf("Using %.0f%% of its memory limit: one more allocation spike gets it OOM-killed.", share),
				70, share)
		}
		if p.ThrottlingRisk {
			add(SeverityWarning, KindPodThrottling, "pod", subject, p.NodeName,
				fmt.Sprintf("Pod %s is being throttled", subject),
				"CPU use has stayed at its limit for several polls in a row, so it is being held back.",
				55, float64(p.UsageCPU))
		}
		if p.WildWest {
			wildWest[p.Namespace] = append(wildWest[p.Namespace], p.Name)
		}
	}

	for ns, names := range wildWest {
		sort.Strings(names)
		shown := names
		if len(shown) > wildWestExamples {
			shown = shown[:wildWestExamples]
		}
		why := "Missing a request or a limit: " + strings.Join(shown, ", ")
		if rest := len(names) - len(shown); rest > 0 {
			why += fmt.Sprintf(" and %d more", rest)
		}
		why += ". The scheduler cannot place them well and nothing caps them."
		noun := "pods"
		if len(names) == 1 {
			noun = "pod"
		}
		add(SeverityInfo, KindWildWest, "namespace", ns, "",
			fmt.Sprintf("Namespace %s has %d %s without full requests and limits", ns, len(names), noun),
			why, 10, float64(len(names)))
	}

	sort.Slice(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if ra, rb := severityRank(a.item.Severity), severityRank(b.item.Severity); ra != rb {
			return ra > rb
		}
		if a.priority != b.priority {
			return a.priority > b.priority
		}
		if a.magnitude != b.magnitude {
			return a.magnitude > b.magnitude
		}
		return a.item.ID < b.item.ID
	})

	out := AttentionDTO{Items: make([]AttentionItemDTO, 0, len(ranked))}
	for _, r := range ranked {
		out.Items = append(out.Items, r.item)
		switch r.item.Severity {
		case SeverityCritical:
			out.Counts.Critical++
		case SeverityWarning:
			out.Counts.Warning++
		default:
			out.Counts.Info++
		}
	}
	return out
}
