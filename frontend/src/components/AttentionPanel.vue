<script setup lang="ts">
import { computed, ref } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { useAttentionStore } from '@/stores/attention'
import type { AttentionItem, AttentionSeverity } from '@/types/api'

// What needs a human, most important first. The backend ranks the list (severity, then which rule
// threatens more, then how far past its threshold — SPECS.md §9.2); this panel only shows it in that
// order, so it must never sort. Colour is never the only signal: each row also carries the severity word.
const store = useAttentionStore()
const attention = computed(() => store.attention)

const TOP = 6
const SEVERITIES: { id: AttentionSeverity; label: string; color: string; icon: string }[] = [
  { id: 'critical', label: 'Critical', color: 'critical', icon: 'mdi-alert-octagon' },
  { id: 'warning', label: 'Warning', color: 'warning', icon: 'mdi-alert' },
  { id: 'info', label: 'Info', color: 'watch', icon: 'mdi-information-outline' },
]
const META = Object.fromEntries(SEVERITIES.map((s) => [s.id, s])) as Record<
  AttentionSeverity,
  (typeof SEVERITIES)[number]
>

// Severities the user switched off. Empty = show everything.
const hidden = ref<Set<AttentionSeverity>>(new Set())
const expanded = ref(false)

function toggle(s: AttentionSeverity) {
  const next = new Set(hidden.value)
  if (next.has(s)) next.delete(s)
  else next.add(s)
  hidden.value = next
}

const visible = computed(() =>
  (attention.value?.items ?? []).filter((i) => !hidden.value.has(i.severity)),
)
const shown = computed(() => (expanded.value ? visible.value : visible.value.slice(0, TOP)))

// Where a row's title links: nodes and namespaces have drilldowns; a pod opens the Workloads list on that pod.
function target(i: AttentionItem): RouteLocationRaw {
  if (i.subjectKind === 'node') return { name: 'node-drilldown', params: { name: i.subject } }
  if (i.subjectKind === 'namespace')
    return { name: 'namespace-drilldown', params: { name: i.subject } }
  const [ns, name] = i.subject.split('/')
  return { name: 'workloads', query: { pod: name, ns } }
}
</script>

<template>
  <v-card class="mb-5 attention" variant="flat" border aria-labelledby="attention-h">
    <v-card-item>
      <v-card-title id="attention-h" class="text-body-1 font-weight-medium">
        Needs attention
        <span class="text-caption text-medium-emphasis font-weight-regular ml-2">worst first</span>
      </v-card-title>
      <template v-if="attention" #append>
        <div class="d-flex ga-2 flex-wrap justify-end" role="group" aria-label="Filter by severity">
          <v-chip
            v-for="s in SEVERITIES"
            :key="s.id"
            :color="s.color"
            size="small"
            :variant="hidden.has(s.id) ? 'outlined' : 'flat'"
            :prepend-icon="s.icon"
            :disabled="attention.counts[s.id] === 0"
            :aria-pressed="!hidden.has(s.id)"
            @click="toggle(s.id)"
          >
            {{ attention.counts[s.id] }} {{ s.label.toLowerCase() }}
          </v-chip>
        </div>
      </template>
    </v-card-item>

    <v-card-text v-if="!attention" class="text-medium-emphasis"
      >Waiting for the first snapshot…</v-card-text
    >
    <v-card-text v-else-if="attention.items.length === 0" class="text-medium-emphasis">
      <v-icon icon="mdi-check-circle-outline" color="healthy" start />
      Nothing needs attention: no node is under pressure, and no pod is close to its limit or being
      throttled.
    </v-card-text>
    <template v-else>
      <v-card-text v-if="visible.length === 0" class="text-medium-emphasis">
        Every severity is filtered out. Switch one back on above.
      </v-card-text>
      <ul v-else class="items">
        <li v-for="i in shown" :key="i.id" :data-kind="i.kind">
          <v-chip
            :color="META[i.severity].color"
            size="small"
            variant="flat"
            :prepend-icon="META[i.severity].icon"
            class="sev"
          >
            {{ META[i.severity].label }}
          </v-chip>
          <div class="what">
            <router-link :to="target(i)" class="title">{{ i.title }}</router-link>
            <span class="text-caption text-medium-emphasis">{{ i.why }}</span>
            <span v-if="i.node" class="text-caption text-medium-emphasis">on {{ i.node }}</span>
          </div>
        </li>
      </ul>
      <v-card-actions v-if="visible.length > TOP">
        <v-btn size="small" variant="text" @click="expanded = !expanded">
          {{ expanded ? 'Show fewer' : `Show ${visible.length - TOP} more` }}
        </v-btn>
      </v-card-actions>
    </template>
  </v-card>
</template>

<style scoped>
.items {
  list-style: none;
  margin: 0;
  padding: 0 16px 8px;
}
.items li {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 8px 0;
  border-top: 1px solid rgba(var(--v-theme-on-surface), 0.12);
}
.sev {
  flex: none;
  min-width: 6.2rem;
  justify-content: flex-start;
}
.what {
  display: grid;
  gap: 2px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.title {
  color: inherit;
  font-weight: 500;
}
</style>
