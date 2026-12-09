<script setup lang="ts">
import type { NodeDTO } from '@/types/api'
import { formatCpu, formatMem, nodeHealthColor } from '@/utils/format'
import NodeBullet from './NodeBullet.vue'

// The overview: one line per node and resource, the same scale for usage, requests and limits. A
// node that looks full because of what it has promised shows it here, and so does one that is full
// because of what it really uses.
defineProps<{ nodes: NodeDTO[] }>()
const emit = defineEmits<{ select: [name: string] }>()

function text(n: NodeDTO, resource: 'cpu' | 'mem'): string {
  const cpu = resource === 'cpu'
  const cap = cpu ? n.capacityCpu : n.capacityMemory
  const p = n.pressure
  const fmt = cpu ? formatCpu : formatMem
  const use = ((cpu ? p.liveCpuPct : p.liveMemPct) / 100) * cap
  const req = ((cpu ? p.requestsCpuPct : p.requestsMemPct) / 100) * cap
  const lim = ((cpu ? p.limitsCpuPct : p.limitsMemPct) / 100) * cap
  const base = `${fmt(use)} used · ${fmt(req)} req · ${fmt(lim)} lim of ${fmt(cap)}`
  return lim > cap ? `${base} · limits over capacity` : base
}
</script>

<template>
  <div>
    <div class="nodes">
      <v-card
        v-for="n in nodes"
        :key="n.name"
        variant="flat"
        border
        :class="['node', { 'not-ready': !n.ready }]"
        :data-node="n.name"
      >
        <v-card-item>
          <v-card-title class="text-body-1">
            <a
              href="#"
              class="node-link"
              :title="`Filter the cards below to ${n.name}`"
              @click.prevent="emit('select', n.name)"
              >{{ n.name }}</a
            >
          </v-card-title>
          <template #append>
            <v-chip :color="nodeHealthColor(n.health)" size="small" variant="flat">{{
              n.health
            }}</v-chip>
          </template>
        </v-card-item>
        <v-card-text class="d-grid ga-2">
          <NodeBullet
            label="CPU"
            :use="n.pressure.liveCpuPct / 100"
            :req="n.pressure.requestsCpuPct / 100"
            :lim="n.pressure.limitsCpuPct / 100"
            :text="text(n, 'cpu')"
          />
          <NodeBullet
            label="Memory"
            :use="n.pressure.liveMemPct / 100"
            :req="n.pressure.requestsMemPct / 100"
            :lim="n.pressure.limitsMemPct / 100"
            :text="text(n, 'mem')"
          />
        </v-card-text>
      </v-card>
      <p v-if="!nodes.length" class="text-medium-emphasis">No nodes.</p>
    </div>
    <p class="legend text-caption text-medium-emphasis mt-3">
      <span><span class="key use" /> live usage (amber from 90% of capacity, red at capacity)</span>
      <span><span class="key req" /> requests</span>
      <span><span class="key lim" /> limits (dashed when over capacity)</span>
    </p>
  </div>
</template>

<style scoped>
.nodes {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(22rem, 100%), 1fr));
  gap: 12px;
}
.d-grid {
  display: grid;
}
.node.not-ready {
  opacity: 0.6;
}
.node-link {
  color: inherit;
  text-decoration: none;
}
.node-link:hover,
.node-link:focus-visible {
  text-decoration: underline;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: center;
}
.key {
  display: inline-block;
  vertical-align: -2px;
}
.key.use {
  width: 14px;
  height: 8px;
  border-radius: 2px;
  background: rgb(var(--v-theme-healthy));
}
.key.req {
  width: 3px;
  height: 14px;
  border-radius: 1px;
  background: rgb(var(--v-theme-watch));
}
.key.lim {
  width: 9px;
  height: 12px;
  border: 2px solid rgb(var(--v-theme-on-surface));
  border-radius: 2px;
}
</style>
