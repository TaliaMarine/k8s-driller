<script setup lang="ts">
import { computed } from 'vue'
import type { PodDTO } from '@/types/api'
import { formatMem } from '@/utils/format'
import {
  fitPoints,
  logPos,
  MiB,
  NEAR_LIMIT,
  OVER_REQUESTED,
  times,
  UNDER_REQUESTED,
  type FitState,
  type PodMemory,
} from '@/utils/sizing'

// Every pod with a memory request and a limit, as a dot: across is peak memory use against the
// request, up is peak use against the limit, both on a log scale. Dot size is the request. The
// quadrants say what to do. Peak is the historical max the backend tracks (SPECS.md §7.1.1).
const props = defineProps<{ pods: PodDTO[] }>()
// Emits "namespace/name", like HexDistribution, so callers can tell kube-system pods apart.
const emit = defineEmits<{ select: [key: string] }>()

const W = 360
const H = 360
const L = 44 // left margin for the y labels
const R = 12
const T = 12
const B = 40 // bottom margin for the x labels
const LO = 0.01
const HI = 10
const TICKS = [0.01, 0.1, 1, 10]

const plot = { w: W - L - R, h: H - T - B }
const X = (v: number) => L + logPos(v, LO, HI) * plot.w
const Y = (v: number) => T + (1 - logPos(v, LO, HI)) * plot.h

const fit = computed(() => fitPoints(props.pods))
const points = computed(() =>
  fit.value.points.map((p) => ({
    key: p.mem.key,
    state: p.state,
    cx: X(p.x),
    cy: Y(p.y),
    r: Math.min(12, Math.max(3, 2 + Math.sqrt(p.mem.req / MiB) / 6)),
    title: `${p.mem.key}: peak ${formatMem(p.mem.peak)}, request ${formatMem(p.mem.req)}, limit ${formatMem(p.mem.lim)}`,
  })),
)

const CLASS: Record<FitState, string> = {
  'near-limit': 'bad',
  'under-requested': 'warn',
  'over-requested': 'quiet',
  fits: 'ok',
}
const WORDS: Record<FitState, string> = {
  'near-limit': 'near the limit: an out-of-memory risk',
  'under-requested': 'more than twice the request: the scheduler is blind to this',
  'over-requested': 'under half the request: reserved, not used',
  fits: 'use sits between its request and its limit',
}
const LISTED = 8

const noLimit = computed(() =>
  fit.value.noLimit
    .slice()
    .sort((a, b) => b.peak / b.req - a.peak / a.req || a.key.localeCompare(b.key))
    .slice(0, LISTED)
    .map((m: PodMemory) => ({
      key: m.key,
      text: m.peak > 0 ? `${times(m.peak / m.req)} its request` : 'no usage figure',
    })),
)
const noRequest = computed(() =>
  fit.value.noRequest
    .slice()
    .sort((a, b) => b.peak - a.peak || a.key.localeCompare(b.key))
    .slice(0, LISTED)
    .map((m: PodMemory) => ({ key: m.key, text: m.peak > 0 ? formatMem(m.peak) : 'no usage' })),
)
const legend = computed(() =>
  (Object.keys(WORDS) as FitState[]).map((s) => ({
    state: s,
    cls: CLASS[s],
    word: WORDS[s],
    n: fit.value.counts[s],
  })),
)
const total = computed(
  () => fit.value.points.length + fit.value.noLimit.length + fit.value.noRequest.length,
)
</script>

<template>
  <div class="fit">
    <figure class="plot">
      <svg
        :viewBox="`0 0 ${W} ${H}`"
        role="img"
        :aria-label="`Fit map of ${points.length} pods: peak memory against request and limit`"
      >
        <g class="grid">
          <line v-for="t in TICKS" :key="`x${t}`" :x1="X(t)" :x2="X(t)" :y1="T" :y2="T + plot.h" />
          <line v-for="t in TICKS" :key="`y${t}`" :x1="L" :x2="L + plot.w" :y1="Y(t)" :y2="Y(t)" />
        </g>
        <line
          class="ref"
          :x1="X(OVER_REQUESTED)"
          :x2="X(OVER_REQUESTED)"
          :y1="T"
          :y2="T + plot.h"
        />
        <line
          class="ref"
          :x1="X(UNDER_REQUESTED)"
          :x2="X(UNDER_REQUESTED)"
          :y1="T"
          :y2="T + plot.h"
        />
        <line class="near" :x1="L" :x2="L + plot.w" :y1="Y(NEAR_LIMIT)" :y2="Y(NEAR_LIMIT)" />
        <text
          v-for="t in TICKS"
          :key="`tx${t}`"
          class="tick"
          :x="X(t)"
          :y="T + plot.h + 16"
          text-anchor="middle"
        >
          {{ t }}×
        </text>
        <text
          v-for="t in TICKS"
          :key="`ty${t}`"
          class="tick"
          :x="L - 6"
          :y="Y(t) + 4"
          text-anchor="end"
        >
          {{ t }}×
        </text>
        <text class="axis" :x="L + plot.w / 2" :y="H - 6" text-anchor="middle">
          peak use ÷ request
        </text>
        <text
          class="axis"
          :x="12"
          :y="T + plot.h / 2"
          text-anchor="middle"
          :transform="`rotate(-90 12 ${T + plot.h / 2})`"
        >
          peak use ÷ limit
        </text>
        <circle
          v-for="p in points"
          :key="p.key"
          class="pt"
          :class="CLASS[p.state]"
          :cx="p.cx"
          :cy="p.cy"
          :r="p.r"
          tabindex="0"
          @click="emit('select', p.key)"
          @keydown.enter="emit('select', p.key)"
        >
          <title>{{ p.title }}</title>
        </circle>
      </svg>
      <figcaption class="text-caption text-medium-emphasis">
        {{ points.length }} of {{ total }} pods placed. Dot size: request. Click a dot to filter the
        list.
      </figcaption>
    </figure>

    <div class="notes">
      <ul class="legend">
        <li v-for="l in legend" :key="l.state">
          <span class="dot" :class="l.cls" /> <b>{{ l.n }}</b> {{ l.word }}
        </li>
      </ul>

      <section v-if="noLimit.length" aria-labelledby="nolimit-h">
        <h4 id="nolimit-h" class="text-caption font-weight-bold">
          Request, no (complete) limit
          <span class="font-weight-regular text-medium-emphasis"
            >{{ fit.noLimit.length }} · cannot be placed</span
          >
        </h4>
        <p class="text-caption text-medium-emphasis">
          Without a limit on every container there is no line to measure against. Listed by how far
          above their request they run.
        </p>
        <ul class="rows">
          <li v-for="c in noLimit" :key="c.key">
            <a href="#" @click.prevent="emit('select', c.key)">{{ c.key }}</a>
            <span class="text-medium-emphasis">{{ c.text }}</span>
          </li>
        </ul>
      </section>

      <section v-if="noRequest.length" aria-labelledby="norequest-h">
        <h4 id="norequest-h" class="text-caption font-weight-bold">
          No request
          <span class="font-weight-regular text-medium-emphasis"
            >{{ fit.noRequest.length }} · nothing to compare with</span
          >
        </h4>
        <p class="text-caption text-medium-emphasis">
          The scheduler does not know these pods need anything, so they can land anywhere. Listed by
          peak use.
        </p>
        <ul class="rows">
          <li v-for="c in noRequest" :key="c.key">
            <a href="#" @click.prevent="emit('select', c.key)">{{ c.key }}</a>
            <span class="text-medium-emphasis">{{ c.text }}</span>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<style scoped>
.fit {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}
@media (max-width: 760px) {
  .fit {
    grid-template-columns: minmax(0, 1fr);
  }
}
.plot {
  margin: 0;
  min-width: 0;
}
svg {
  width: 100%;
  height: auto;
  display: block;
  background: rgb(var(--v-theme-surface));
  border: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  border-radius: 4px;
}
.grid line {
  stroke: rgba(var(--v-theme-on-surface), 0.12);
}
.ref {
  stroke: rgba(var(--v-theme-on-surface), 0.5);
  stroke-dasharray: 4 4;
}
.near {
  stroke: rgb(var(--v-theme-critical));
  stroke-dasharray: 2 3;
  opacity: 0.8;
}
.tick,
.axis {
  font-size: 11px;
  fill: rgba(var(--v-theme-on-surface), 0.6);
}
.pt {
  stroke: rgb(var(--v-theme-surface));
  stroke-width: 1.5;
  fill-opacity: 0.75;
  cursor: pointer;
}
.pt:focus-visible {
  outline: 2px solid rgb(var(--v-theme-primary));
}
.pt.ok {
  fill: rgb(var(--v-theme-healthy));
}
.pt.warn {
  fill: rgb(var(--v-theme-warning));
}
.pt.bad {
  fill: rgb(var(--v-theme-critical));
}
.pt.quiet {
  fill: rgba(var(--v-theme-on-surface), 0.5);
}
figcaption {
  margin-top: 8px;
}
.notes {
  display: grid;
  gap: 16px;
  min-width: 0;
}
.legend {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 8px;
  font-size: 0.875rem;
}
.dot {
  display: inline-block;
  width: 0.7rem;
  height: 0.7rem;
  border-radius: 50%;
  vertical-align: -1px;
  margin-right: 2px;
}
.dot.ok {
  background: rgb(var(--v-theme-healthy));
}
.dot.warn {
  background: rgb(var(--v-theme-warning));
}
.dot.bad {
  background: rgb(var(--v-theme-critical));
}
.dot.quiet {
  background: rgba(var(--v-theme-on-surface), 0.5);
}
h4 {
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
h4 span {
  text-transform: none;
  letter-spacing: 0;
}
section p {
  margin: 4px 0 8px;
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  border-top: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  font-size: 0.875rem;
}
.rows li {
  padding: 4px 0;
  border-bottom: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: space-between;
  overflow-wrap: anywhere;
}
.rows a {
  color: inherit;
}
</style>
