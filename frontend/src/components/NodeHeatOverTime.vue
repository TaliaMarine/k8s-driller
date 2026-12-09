<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { NodeDTO } from '@/types/api'
import { heatHot, heatShade, hourLabel, hourlyAverage, hourStarts } from '@/utils/sizing'

// When the pressure happened: one row per node, one column per hour of the last day. Shade is the
// hour's average use of the node's capacity (from the node_exporter series behind
// /api/v1/history/nodes/{name}). Amber marks an hour at or above 90% of capacity; the rest is shade
// only, so a spike that comes and goes shows up as a column. An hour without samples is left empty,
// never drawn as a false zero.
const props = defineProps<{ nodes: NodeDTO[] }>()

type Metric = 'mem' | 'cpu'
const metric = ref<Metric>('mem')
const METRICS: { id: Metric; label: string }[] = [
  { id: 'mem', label: 'Memory' },
  { id: 'cpu', label: 'CPU' },
]

interface HistoryResponse {
  cpu: { Timestamp: string; Value: number }[] | null
  memory: { Timestamp: string; Value: number }[] | null
}

interface NodeSeries {
  mem: (number | null)[]
  cpu: (number | null)[]
}

const hours = ref<number[]>(hourStarts(Date.now()))
const series = ref<Record<string, NodeSeries | null>>({})
const loading = ref(false)
const fetchedAt = ref<number | null>(null)

// The node list is a fresh array on every SSE push; only a change in which nodes exist (or their
// capacity, which turns usage into a share) is worth another round of Prometheus queries.
const nodeKey = computed(() =>
  props.nodes.map((n) => `${n.name}:${n.capacityCpu}:${n.capacityMemory}`).join('|'),
)

let latest = 0
async function load() {
  const seq = ++latest
  loading.value = true
  const starts = hourStarts(Date.now())
  const nodes = props.nodes
  const results = await Promise.allSettled(
    nodes.map(async (n) => {
      const res = await fetch(`/api/v1/history/nodes/${encodeURIComponent(n.name)}`, {
        credentials: 'include',
      })
      if (!res.ok) throw new Error(`${res.status}`)
      const body = (await res.json()) as HistoryResponse
      const mem = hourlyAverage(body.memory, starts).map((v) =>
        v === null || !(n.capacityMemory > 0) ? null : v / n.capacityMemory,
      )
      const cpu = hourlyAverage(body.cpu, starts).map((v) =>
        v === null || !(n.capacityCpu > 0) ? null : v / n.capacityCpu,
      )
      return { name: n.name, value: { mem, cpu } as NodeSeries }
    }),
  )
  if (seq !== latest) return // a newer load (node set changed, or Reload) owns the result
  const next: Record<string, NodeSeries | null> = {}
  nodes.forEach((n, i) => {
    const r = results[i]
    next[n.name] = r.status === 'fulfilled' ? r.value.value : null
  })
  hours.value = starts
  series.value = next
  fetchedAt.value = Date.now()
  loading.value = false
}

onMounted(load)
watch(nodeKey, load)

const cols = computed(() =>
  hours.value.map((h, i) => ({ i, label: i % 6 === 0 ? hourLabel(h) : '', full: hourLabel(h) })),
)

interface Cell {
  key: string
  shade: number
  hot: boolean
  empty: boolean
  text: string
}

const rows = computed(() =>
  props.nodes.map((n) => {
    const s = series.value[n.name]
    const values = s ? s[metric.value] : []
    const what = metric.value === 'mem' ? 'memory' : 'CPU'
    const cells: Cell[] = hours.value.map((h, i) => {
      const v = values[i] ?? null
      return {
        key: `${n.name}-${i}`,
        shade: v === null ? 0 : heatShade(v),
        hot: v !== null && heatHot(v),
        empty: v === null,
        text:
          v === null
            ? `${n.name} · ${hourLabel(h)} · no ${what} history`
            : `${n.name} · ${hourLabel(h)} · ${what} ${Math.round(v * 100)}% of capacity on average`,
      }
    })
    return { node: n, cells, missing: s === null }
  }),
)

const anyData = computed(() => Object.values(series.value).some((s) => s !== null))
</script>

<template>
  <div class="heat">
    <div class="d-flex align-center ga-3 flex-wrap">
      <v-btn-toggle
        v-model="metric"
        mandatory
        density="compact"
        color="watch"
        variant="outlined"
        divided
      >
        <v-btn v-for="m in METRICS" :key="m.id" :value="m.id" size="small">{{ m.label }}</v-btn>
      </v-btn-toggle>
      <v-spacer />
      <v-btn
        size="small"
        variant="text"
        prepend-icon="mdi-refresh"
        :loading="loading"
        @click="load"
      >
        Reload
      </v-btn>
    </div>

    <v-alert
      v-if="!loading && fetchedAt && !anyData"
      type="info"
      variant="tonal"
      density="compact"
      class="mt-3"
    >
      No usage history: Prometheus is not configured, or has no node_exporter series for these
      nodes.
    </v-alert>

    <div v-else class="grid-wrap mt-3">
      <div
        class="grid"
        :style="{ '--cols': cols.length }"
        role="table"
        :aria-label="`${metric} by node and hour, last 24 hours`"
      >
        <div class="row head" role="row">
          <span role="columnheader" class="name" />
          <span
            v-for="c in cols"
            :key="c.i"
            role="columnheader"
            class="hour"
            :aria-label="c.full"
            >{{ c.label }}</span
          >
        </div>
        <div v-for="r in rows" :key="r.node.name" class="row" role="row" :data-node="r.node.name">
          <span role="rowheader" class="name" :title="r.node.name">{{ r.node.name }}</span>
          <span
            v-for="c in r.cells"
            :key="c.key"
            role="cell"
            class="cell"
            :class="{ hot: c.hot, empty: c.empty }"
            :style="
              c.empty
                ? undefined
                : {
                    background: `color-mix(in srgb, ${c.hot ? 'rgb(var(--v-theme-warning))' : 'rgb(var(--v-theme-watch))'} ${c.shade}%, rgba(var(--v-theme-on-surface), 0.06))`,
                  }
            "
            :title="c.text"
            :aria-label="c.text"
          />
        </div>
      </div>
    </div>
    <p class="text-caption text-medium-emphasis mt-3 mb-0">
      Shade: the hour's average share of the node's capacity.
      <span class="key">at or above 90%</span> <span class="key none">no samples</span>
    </p>
  </div>
</template>

<style scoped>
.grid-wrap {
  overflow-x: auto;
}
.grid {
  display: grid;
  gap: 2px;
  min-width: 28rem;
}
.row {
  display: grid;
  grid-template-columns: 6rem repeat(var(--cols), minmax(0, 1fr));
  gap: 2px;
  align-items: center;
}
@media (max-width: 599px) {
  .row {
    grid-template-columns: 3.6rem repeat(var(--cols), minmax(0, 1fr));
    gap: 1px;
  }
}
.hour {
  font-size: 0.65rem;
  color: rgba(var(--v-theme-on-surface), 0.6);
  white-space: nowrap;
  overflow: visible;
  height: 1rem;
}
.name {
  font-size: 0.75rem;
  color: rgba(var(--v-theme-on-surface), 0.7);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cell {
  height: 1.5rem;
  border-radius: 2px;
  background: rgba(var(--v-theme-on-surface), 0.06);
}
.cell.empty,
.key.none {
  background-image: repeating-linear-gradient(
    135deg,
    rgba(var(--v-theme-on-surface), 0.18) 0 2px,
    transparent 2px 6px
  );
}
.cell.hot,
.key:not(.none) {
  box-shadow: inset 0 0 0 1px rgb(var(--v-theme-warning));
}
.cell:hover {
  outline: 2px solid rgb(var(--v-theme-primary));
  z-index: 1;
}
.key {
  border-radius: 3px;
  padding: 0 6px;
}
</style>
