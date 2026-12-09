<script setup lang="ts">
import { computed } from 'vue'
import type { NodeDTO } from '@/types/api'
import { formatCpu, formatMem, nodeHealthColor } from '@/utils/format'
import { fill, usageColor } from '@/utils/sizing'

// Three lanes per resource on one scale: what is requested, what is really used, and what the
// limits add up to. The right-hand end of every lane is the node's capacity. Limits above it are
// drawn to the end, with a solid cap, and labelled.
const props = defineProps<{ nodes: NodeDTO[] }>()
const emit = defineEmits<{ select: [name: string] }>()

interface Lane {
  name: string
  kind: 'req' | 'use' | 'lim'
  share: number
  text: string
  color?: string
}

interface Section {
  key: 'cpu' | 'mem'
  label: string
  capacity: string
  lanes: Lane[]
}

function sections(n: NodeDTO): Section[] {
  return (['mem', 'cpu'] as const).map((key) => {
    const cpu = key === 'cpu'
    const cap = cpu ? n.capacityCpu : n.capacityMemory
    const fmt = cpu ? formatCpu : formatMem
    const p = n.pressure
    const shares = {
      req: (cpu ? p.requestsCpuPct : p.requestsMemPct) / 100,
      use: (cpu ? p.liveCpuPct : p.liveMemPct) / 100,
      lim: (cpu ? p.limitsCpuPct : p.limitsMemPct) / 100,
    }
    const line = (share: number) => `${fmt(share * cap)} · ${Math.round(share * 100)}%`
    return {
      key,
      label: cpu ? 'CPU' : 'Memory',
      capacity: fmt(cap),
      lanes: [
        { name: 'requests', kind: 'req', share: shares.req, text: line(shares.req) },
        {
          name: 'usage',
          kind: 'use',
          share: shares.use,
          text: line(shares.use),
          color: `rgb(var(--v-theme-${usageColor(shares.use)}))`,
        },
        {
          name: 'limits',
          kind: 'lim',
          share: shares.lim,
          text: `${line(shares.lim)}${shares.lim > 1 ? ' · over capacity' : ''}`,
        },
      ],
    }
  })
}

const rows = computed(() => props.nodes.map((n) => ({ n, sections: sections(n) })))
</script>

<template>
  <div class="lanes-view">
    <v-card
      v-for="r in rows"
      :key="r.n.name"
      variant="flat"
      border
      :class="['node', { 'not-ready': !r.n.ready }]"
      :data-node="r.n.name"
    >
      <v-card-item>
        <v-card-title class="text-body-1">
          <a
            href="#"
            class="node-link"
            :title="`Filter the cards below to ${r.n.name}`"
            @click.prevent="emit('select', r.n.name)"
            >{{ r.n.name }}</a
          >
        </v-card-title>
        <template #append>
          <v-chip :color="nodeHealthColor(r.n.health)" size="small" variant="flat">{{
            r.n.health
          }}</v-chip>
        </template>
      </v-card-item>
      <v-card-text class="pair">
        <section v-for="s in r.sections" :key="s.key">
          <h4 class="text-caption font-weight-bold mb-2">
            {{ s.label }}
            <span class="font-weight-regular text-medium-emphasis">of {{ s.capacity }}</span>
          </h4>
          <div class="lane-list">
            <div v-for="l in s.lanes" :key="l.kind" class="lane">
              <span class="ll text-caption text-medium-emphasis">{{ l.name }}</span>
              <div class="tr" role="img" :aria-label="`${l.name}: ${l.text}`">
                <i
                  :class="l.kind"
                  :style="{ width: `${fill(l.share, 1) * 100}%`, background: l.color }"
                />
                <i v-if="l.kind === 'lim' && l.share > 1" class="over" />
              </div>
              <span class="lv text-caption text-medium-emphasis">{{ l.text }}</span>
            </div>
          </div>
        </section>
      </v-card-text>
    </v-card>
    <p v-if="!nodes.length" class="text-medium-emphasis">No nodes.</p>
  </div>
</template>

<style scoped>
.lanes-view {
  display: grid;
  gap: 12px;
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
.pair {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
  gap: 20px;
}
h4 {
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
h4 span {
  text-transform: none;
  letter-spacing: 0;
}
.lane-list {
  display: grid;
  gap: 8px;
}
.lane {
  display: grid;
  grid-template-columns: 4.4rem minmax(0, 1fr);
  gap: 2px 8px;
  align-items: center;
}
.tr {
  position: relative;
  height: 0.7rem;
  background: rgba(var(--v-theme-on-surface), 0.08);
  border-radius: 3px;
  overflow: hidden;
  min-width: 0;
}
.tr i {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  display: block;
}
.tr i.req {
  background: rgb(var(--v-theme-watch));
}
.tr i.lim {
  background: repeating-linear-gradient(
    135deg,
    rgba(var(--v-theme-on-surface), 0.5) 0 2px,
    transparent 2px 6px
  );
}
.tr i.over {
  right: 0;
  left: auto;
  width: 6px;
  background: rgb(var(--v-theme-on-surface));
  opacity: 0.8;
}
.lv {
  grid-column: 2;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
</style>
