<script setup lang="ts">
import { computed } from 'vue'
import { fill, usageColor } from '@/utils/sizing'

// One resource on one node as a bullet: the bar is live usage, the solid tick the sum of requests,
// the hollow marker the sum of limits, and the end of the track is the node's capacity. Limits
// beyond the capacity stop at the end, dashed. All three are shares of capacity (1 = 100%).
const props = defineProps<{
  label: string
  use: number
  req: number
  lim: number
  text: string
}>()

const useW = computed(() => `${fill(props.use, 1) * 100}%`)
const reqAt = computed(() => `${fill(props.req, 1) * 100}%`)
const limAt = computed(() => `${fill(props.lim, 1) * 100}%`)
const over = computed(() => props.lim > 1)
const useColor = computed(() => `rgb(var(--v-theme-${usageColor(props.use)}))`)
</script>

<template>
  <div class="bl">
    <span class="bn text-caption text-medium-emphasis">{{ label }}</span>
    <div class="btr" role="img" :aria-label="`${label}: ${text}`">
      <i class="buse" :style="{ width: useW, background: useColor }" />
      <b v-if="req > 0" class="btick" :style="{ left: reqAt }" />
      <b v-if="lim > 0" class="blim" :class="{ over }" :style="{ left: limAt }" />
    </div>
    <span class="bv text-caption text-medium-emphasis">{{ text }}</span>
  </div>
</template>

<style scoped>
.bl {
  display: grid;
  grid-template-columns: 3.4rem minmax(0, 1fr);
  gap: 2px 12px;
  align-items: center;
}
.btr {
  position: relative;
  height: 0.9rem;
  background: rgba(var(--v-theme-on-surface), 0.08);
  border-radius: 3px;
  min-width: 0;
}
.buse {
  position: absolute;
  left: 0;
  top: 3px;
  bottom: 3px;
  border-radius: 2px;
}
.btick {
  position: absolute;
  top: -2px;
  bottom: -2px;
  width: 3px;
  margin-left: -1px;
  background: rgb(var(--v-theme-watch));
  border-radius: 1px;
}
.blim {
  position: absolute;
  top: 2px;
  bottom: 2px;
  width: 9px;
  margin-left: -5px;
  border: 2px solid rgb(var(--v-theme-on-surface));
  border-radius: 2px;
  background: transparent;
}
.blim.over {
  border-style: dashed;
}
.bv {
  grid-column: 2;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
</style>
