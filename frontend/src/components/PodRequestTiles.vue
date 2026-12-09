<script setup lang="ts">
import { computed } from 'vue'
import type { PodDTO } from '@/types/api'
import { formatMem } from '@/utils/format'
import { largestOn, MiB, tileState, times, type TileState } from '@/utils/sizing'

// Where a node's memory goes: its largest pods as tiles. A tile's share of the row follows its
// request (or its peak, when that is larger), and its colour is peak use against request. Hatched
// tiles have nothing to compare with.
const props = defineProps<{ pods: PodDTO[]; perNode: number }>()
// Emits "namespace/name", like HexDistribution, so callers can tell kube-system pods apart.
const emit = defineEmits<{ select: [key: string] }>()

const CLASS: Record<TileState, string> = {
  fits: 'ok',
  above: 'warn',
  double: 'bad',
  none: 'none',
  unknown: 'none',
}
const WORDS: Record<TileState, string> = {
  fits: 'fits its request',
  above: 'above its request',
  double: 'more than twice its request',
  none: 'no request',
  unknown: 'no usage figure',
}

const rows = computed(() => {
  const names = [...new Set(props.pods.map((p) => p.nodeName).filter(Boolean))].sort()
  return names.map((node) => {
    const tiles = largestOn(props.pods, node, props.perNode).map((m) => {
      const state = tileState(m)
      return {
        key: m.key,
        name: m.pod.name,
        ns: m.pod.namespace,
        grow: Math.max(m.req, m.peak, MiB) / MiB,
        cls: CLASS[state],
        label:
          state === 'none'
            ? 'no request'
            : state === 'unknown'
              ? 'no usage'
              : times(m.peak / m.req),
        use: m.peak > 0 ? formatMem(m.peak) : '—',
        title: `${m.key}: peak ${m.peak > 0 ? formatMem(m.peak) : 'unknown'}, ${m.req > 0 ? `request ${formatMem(m.req)}` : 'no request'}${m.lim > 0 ? `, limit ${formatMem(m.lim)}` : ', no (complete) limit'}. ${WORDS[state]}.`,
      }
    })
    const total = props.pods.filter((p) => p.nodeName === node).length
    return { node, tiles, total }
  })
})
</script>

<template>
  <div class="tiles-view">
    <p class="legend text-caption text-medium-emphasis">
      Tile size: the request (or the peak, when that is larger). Colour: peak use against request.
      <span class="key ok">fits</span> <span class="key warn">above</span>
      <span class="key bad">more than twice</span>
      <span class="key none">no request or usage: hatched</span>
    </p>
    <section v-for="r in rows" :key="r.node" class="row" :data-node="r.node">
      <h3 class="text-body-2 font-weight-medium">
        {{ r.node }}
        <span class="text-caption font-weight-regular text-medium-emphasis"
          >memory, largest {{ r.tiles.length }} of {{ r.total }} pods</span
        >
      </h3>
      <div class="tiles">
        <button
          v-for="t in r.tiles"
          :key="t.key"
          type="button"
          class="tile"
          :class="t.cls"
          :style="{ flex: `${t.grow} 1 0` }"
          :title="t.title"
          :aria-label="t.title"
          @click="emit('select', t.key)"
        >
          <b>{{ t.name }}</b>
          <span>{{ t.label }}</span>
          <small>{{ t.ns }} · {{ t.use }}</small>
        </button>
      </div>
    </section>
    <p v-if="!rows.length" class="text-medium-emphasis">No scheduled pods.</p>
  </div>
</template>

<style scoped>
.tiles-view {
  display: grid;
  gap: 16px;
}
.legend {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  align-items: center;
}
.key {
  border-radius: 3px;
  padding: 0 6px;
}
.row {
  display: grid;
  gap: 4px;
}
h3 {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  align-items: baseline;
}
.tiles {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  min-height: 5.5rem;
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 4px;
  padding: 3px;
}
.tile {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: flex-start;
  gap: 2px;
  min-width: 6.5rem;
  min-height: 4.5rem;
  padding: 8px;
  border: 0;
  border-radius: 3px;
  background: rgba(var(--v-theme-on-surface), 0.08);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  overflow: hidden;
}
.tile:focus-visible {
  outline: 2px solid rgb(var(--v-theme-primary));
  outline-offset: 1px;
}
.tile b {
  max-width: 100%;
  font-weight: 500;
  font-size: 0.75rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tile span {
  font-size: 0.75rem;
  font-variant-numeric: tabular-nums;
}
.tile small {
  color: rgba(var(--v-theme-on-surface), 0.6);
  font-size: 0.7rem;
  overflow-wrap: anywhere;
}
.tile.ok,
.key.ok {
  background: color-mix(in srgb, rgb(var(--v-theme-healthy)) 24%, rgb(var(--v-theme-surface)));
}
.tile.warn,
.key.warn {
  background: color-mix(in srgb, rgb(var(--v-theme-warning)) 26%, rgb(var(--v-theme-surface)));
}
.tile.bad,
.key.bad {
  background: color-mix(in srgb, rgb(var(--v-theme-critical)) 30%, rgb(var(--v-theme-surface)));
}
.tile.ok {
  box-shadow: inset 3px 0 0 rgb(var(--v-theme-healthy));
}
.tile.warn {
  box-shadow: inset 3px 0 0 rgb(var(--v-theme-warning));
}
.tile.bad {
  box-shadow: inset 3px 0 0 rgb(var(--v-theme-critical));
}
.tile.none,
.key.none {
  background-color: rgb(var(--v-theme-surface));
  background-image: repeating-linear-gradient(
    135deg,
    rgba(var(--v-theme-on-surface), 0.16) 0 2px,
    transparent 2px 8px
  );
}
</style>
