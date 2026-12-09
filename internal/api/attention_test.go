package api

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/TaliaMarine/k8s-driller/internal/pressure"
)

func healthyNode(name string) NodeDTO {
	return NodeDTO{Name: name, Ready: true, Health: NodeHealthy, PodCount: 5}
}

func ids(a AttentionDTO) []string {
	out := make([]string, len(a.Items))
	for i, it := range a.Items {
		out[i] = it.ID
	}
	return out
}

func TestDeriveAttention_NothingWrongIsAnEmptyNonNilList(t *testing.T) {
	got := deriveAttention(ClusterSummaryDTO{Nodes: []NodeDTO{healthyNode("a")}}, []PodDTO{{Namespace: "x", Name: "p"}})
	if got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("want empty non-nil items, got %#v", got.Items)
	}
	b, _ := json.Marshal(got)
	if !strings.Contains(string(b), `"items":[]`) {
		t.Fatalf("items must serialise as [], got %s", b)
	}
	if (got.Counts != AttentionCounts{}) {
		t.Fatalf("counts = %+v, want zero", got.Counts)
	}
}

func TestDeriveAttention_SeverityThenRuleThenMagnitude(t *testing.T) {
	notReady := healthyNode("down")
	notReady.Ready = false

	memHot := healthyNode("mem-hot")
	memHot.Pressure = pressure.NodePressure{LiveMemPct: 95}
	memHotter := healthyNode("mem-hotter")
	memHotter.Pressure = pressure.NodePressure{LiveMemPct: 99}

	cpuHot := healthyNode("cpu-hot")
	cpuHot.Pressure = pressure.NodePressure{LiveCPUPct: 97}

	over := healthyNode("over")
	over.Pressure = pressure.NodePressure{OvercommitMem: true, LimitsMemPct: 150, OvercommitCPU: true, LimitsCPUPct: 300}

	cordoned := healthyNode("cordoned")
	cordoned.Unschedulable = true

	full := healthyNode("full")
	full.Pressure = pressure.NodePressure{RequestsCPUPct: 93}

	pods := []PodDTO{
		{Namespace: "a", Name: "oom", NodeName: "over", OOMRisk: true, UsageMem: 95, Containers: []ContainerDTO{{LimitsMem: new(int64(100))}}},
		{Namespace: "a", Name: "slow", NodeName: "over", ThrottlingRisk: true},
		{Namespace: "a", Name: "wild", WildWest: true},
	}
	got := deriveAttention(ClusterSummaryDTO{Nodes: []NodeDTO{full, cordoned, over, cpuHot, memHot, notReady, memHotter}}, pods)

	want := []string{
		// critical: whole-node problems first (not ready, memory, CPU), then the pod
		"node-not-ready/down",
		"node-mem-pressure/mem-hotter",
		"node-mem-pressure/mem-hot",
		"node-cpu-pressure/cpu-hot",
		"pod-oom-risk/a/oom",
		// warning: throttling, then overcommit (memory before CPU), then cordoned
		"pod-throttling-risk/a/slow",
		"node-overcommit-mem/over",
		"node-overcommit-cpu/over",
		"node-unschedulable/cordoned",
		// info
		"node-requests-full/full",
		"namespace-wild-west/a",
	}
	if g := ids(got); !reflect.DeepEqual(g, want) {
		t.Fatalf("order\n got: %v\nwant: %v", g, want)
	}
	if want := (AttentionCounts{Critical: 5, Warning: 4, Info: 2}); got.Counts != want {
		t.Fatalf("counts = %+v, want %+v", got.Counts, want)
	}
}

func TestDeriveAttention_SeverityBeatsRulePriority(t *testing.T) {
	// "requests full" (info) has a higher rule priority than "cordoned"
	// (warning), so only the severity comparison can put the warning first.
	cordoned := healthyNode("cordoned")
	cordoned.Unschedulable = true
	full := healthyNode("full")
	full.Pressure = pressure.NodePressure{RequestsMemPct: 99}
	got := deriveAttention(ClusterSummaryDTO{Nodes: []NodeDTO{full, cordoned}}, nil)
	if g := ids(got); !reflect.DeepEqual(g, []string{"node-unschedulable/cordoned", "node-requests-full/full"}) {
		t.Fatalf("a warning must outrank an info item whatever their rule priorities, got %v", g)
	}
}

func TestDeriveAttention_NotReadyNodeHidesItsStalePressure(t *testing.T) {
	n := healthyNode("down")
	n.Ready = false
	n.Pressure = pressure.NodePressure{LiveMemPct: 99, LiveCPUPct: 99, OvercommitMem: true, RequestsMemPct: 99}
	got := deriveAttention(ClusterSummaryDTO{Nodes: []NodeDTO{n}}, nil)
	if g := ids(got); !reflect.DeepEqual(g, []string{"node-not-ready/down"}) {
		t.Fatalf("a not-Ready node must only report that it is not Ready, got %v", g)
	}
}

func TestDeriveAttention_PodItemsCarryNodeAndShare(t *testing.T) {
	pods := []PodDTO{{
		Namespace: "prod", Name: "api-0", NodeName: "w1", OOMRisk: true, UsageMem: 95,
		Containers: []ContainerDTO{{LimitsMem: new(int64(60))}, {LimitsMem: new(int64(40))}, {}}, // limits sum over containers that have one
	}}
	it := deriveAttention(ClusterSummaryDTO{}, pods).Items[0]
	if it.SubjectKind != "pod" || it.Subject != "prod/api-0" || it.Node != "w1" {
		t.Fatalf("subject/node wrong: %+v", it)
	}
	if !strings.Contains(it.Why, "95%") {
		t.Fatalf("why should state the 95%% share of the limit, got %q", it.Why)
	}
}

func TestDeriveAttention_WildWestIsOneItemPerNamespace(t *testing.T) {
	pods := []PodDTO{
		{Namespace: "b", Name: "only", WildWest: true},
		{Namespace: "a", Name: "p5", WildWest: true},
		{Namespace: "a", Name: "p1", WildWest: true},
		{Namespace: "a", Name: "p3", WildWest: true},
		{Namespace: "a", Name: "p2", WildWest: true},
		{Namespace: "a", Name: "p4", WildWest: true},
		{Namespace: "c", Name: "fine"},
	}
	got := deriveAttention(ClusterSummaryDTO{}, pods)
	if g := ids(got); !reflect.DeepEqual(g, []string{"namespace-wild-west/a", "namespace-wild-west/b"}) {
		t.Fatalf("want the namespace with more offenders first, got %v", g)
	}
	a, b := got.Items[0], got.Items[1]
	if !strings.Contains(a.Title, "5 pods") || !strings.Contains(a.Why, "p1, p2, p3 and 2 more") {
		t.Fatalf("namespace a: %q / %q", a.Title, a.Why)
	}
	if !strings.Contains(b.Title, "1 pod ") {
		t.Fatalf("singular noun expected: %q", b.Title)
	}
}

func TestDeriveAttention_OrderDoesNotDependOnInputOrder(t *testing.T) {
	var nodes []NodeDTO
	var pods []PodDTO
	for _, name := range []string{"n1", "n2", "n3", "n4", "n5"} {
		n := healthyNode(name)
		n.Pressure = pressure.NodePressure{LiveMemPct: 95, OvercommitCPU: true, LimitsCPUPct: 150} // identical on purpose: ties
		nodes = append(nodes, n)
		pods = append(pods, PodDTO{Namespace: "ns", Name: "oom-" + name, NodeName: name, OOMRisk: true, UsageMem: 90, Containers: []ContainerDTO{{LimitsMem: new(int64(100))}}})
	}
	want := ids(deriveAttention(ClusterSummaryDTO{Nodes: nodes}, pods))
	r := rand.New(rand.NewSource(1))
	for range 20 {
		r.Shuffle(len(nodes), func(a, b int) { nodes[a], nodes[b] = nodes[b], nodes[a] })
		r.Shuffle(len(pods), func(a, b int) { pods[a], pods[b] = pods[b], pods[a] })
		if got := ids(deriveAttention(ClusterSummaryDTO{Nodes: nodes}, pods)); !reflect.DeepEqual(got, want) {
			t.Fatalf("order changed with input order\n got: %v\nwant: %v", got, want)
		}
	}
}
