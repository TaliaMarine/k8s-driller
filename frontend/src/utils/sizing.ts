// Pure helpers behind the "sizing" visualizations (node bullets/lanes, pod request
// tiles, fit map, heat-over-time). Kept free of Vue so the math is easy to reason
// about; the components only draw what these return.
//
// The views are an explanation layer: the pressure states themselves (OOM-Risk,
// Throttling-Risk, Overcommit, ...) come from the backend (SPECS.md §9) and are
// never re-derived here. The thresholds below only decide how a dot or tile is
// shaded, and are named after the ones the backend uses by default.
import type { PodDTO } from '@/types/api'

/** Peak use at or above this share of the memory limit reads as an out-of-memory risk (backend default: 90%). */
export const NEAR_LIMIT = 0.9
/** Peak use above this multiple of the request: the scheduler under-counts this workload. */
export const UNDER_REQUESTED = 2
/** Peak use below this share of the request: reserved but unused. A sizing note, not a state. */
export const OVER_REQUESTED = 0.5

/** part / whole, never negative, 0 when there is no whole to compare with. */
export function fraction(part: number, whole: number): number {
  return whole > 0 && Number.isFinite(part) ? Math.max(0, part / whole) : 0
}

/** A bar's length as a share of its track: the fraction clamped to 0..1. */
export function fill(part: number, whole: number): number {
  return Math.min(1, fraction(part, whole))
}

/** Position on a log axis from lo to hi, 0..1 (values outside are clamped to the edges). */
export function logPos(v: number, lo: number, hi: number): number {
  const x = Math.min(hi, Math.max(lo, v))
  return (Math.log10(x) - Math.log10(lo)) / (Math.log10(hi) - Math.log10(lo))
}

/** A multiple: "4.0×" below ten, "12×" above. */
export function times(x: number): string {
  return x < 10 ? `${x.toFixed(1)}×` : `${Math.round(x)}×`
}

/** Theme color name for a usage share of a node's capacity: the same bands NodeAllocationBar uses. */
export function usageColor(share: number): 'healthy' | 'warning' | 'critical' {
  if (share >= 1) return 'critical'
  if (share >= NEAR_LIMIT) return 'warning'
  return 'healthy'
}

export const MiB = 1024 ** 2

export function podKey(pod: PodDTO): string {
  return `${pod.namespace}/${pod.name}`
}

function sum(pod: PodDTO, field: 'requestsMem' | 'limitsMem'): number {
  return pod.containers.reduce((total, c) => total + (c[field] ?? 0), 0)
}

export interface PodMemory {
  pod: PodDTO
  key: string
  /** Sum of the containers' memory requests; 0 when none is set. */
  req: number
  /** Sum of the containers' memory limits, only when every container has one: a partial sum would understate the ceiling. 0 otherwise. */
  lim: number
  /** The highest memory use observed (historical max, never below current use). */
  peak: number
}

export function podMemory(pod: PodDTO): PodMemory {
  const everyLimited =
    pod.containers.length > 0 && pod.containers.every((c) => (c.limitsMem ?? 0) > 0)
  return {
    pod,
    key: podKey(pod),
    req: sum(pod, 'requestsMem'),
    lim: everyLimited ? sum(pod, 'limitsMem') : 0,
    peak: Math.max(pod.maxUsageMem ?? 0, pod.usageMem),
  }
}

export type FitState = 'near-limit' | 'under-requested' | 'over-requested' | 'fits'

export interface FitPoint {
  mem: PodMemory
  /** peak / request */
  x: number
  /** peak / limit */
  y: number
  state: FitState
}

/**
 * The fit map's data, on memory: every pod with a request, a (complete) limit and a usage figure is a point;
 * the rest are listed beside the map, because without one of those numbers there is nothing to measure against.
 */
export function fitPoints(pods: PodDTO[]): {
  points: FitPoint[]
  noLimit: PodMemory[]
  noRequest: PodMemory[]
  counts: Record<FitState, number>
} {
  const points: FitPoint[] = []
  const noLimit: PodMemory[] = []
  const noRequest: PodMemory[] = []
  const counts: Record<FitState, number> = {
    'near-limit': 0,
    'under-requested': 0,
    'over-requested': 0,
    fits: 0,
  }
  for (const pod of pods) {
    const mem = podMemory(pod)
    if (!(mem.req > 0)) {
      noRequest.push(mem)
      continue
    }
    if (!(mem.lim > 0)) {
      noLimit.push(mem)
      continue
    }
    if (!(mem.peak > 0)) continue
    const x = mem.peak / mem.req
    const y = mem.peak / mem.lim
    const state: FitState =
      y >= NEAR_LIMIT
        ? 'near-limit'
        : x > UNDER_REQUESTED
          ? 'under-requested'
          : x < OVER_REQUESTED
            ? 'over-requested'
            : 'fits'
    counts[state]++
    points.push({ mem, x, y, state })
  }
  return { points, noLimit, noRequest, counts }
}

export type TileState = 'none' | 'unknown' | 'fits' | 'above' | 'double'

/**
 * A tile's colour is memory use against its request: green while it fits, amber above the request, red above
 * twice it. Hatched when there is no request to compare with, or no usage figure.
 */
export function tileState(m: PodMemory): TileState {
  if (!(m.req > 0)) return 'none'
  if (!(m.peak > 0)) return 'unknown'
  const r = m.peak / m.req
  if (r <= 1) return 'fits'
  return r <= UNDER_REQUESTED ? 'above' : 'double'
}

/** The pods on one node that matter most for memory (the larger of request and peak), at most n. */
export function largestOn(pods: PodDTO[], node: string, n: number): PodMemory[] {
  const size = (m: PodMemory) => Math.max(m.req, m.peak)
  return pods
    .filter((p) => p.nodeName === node)
    .map(podMemory)
    .sort((a, b) => size(b) - size(a) || a.key.localeCompare(b.key))
    .slice(0, n)
}

/** Shade of a heat cell: a share 0..100 of the colour mixed into the background; 0 for no use at all. */
export function heatShade(v: number): number {
  if (!(v > 0)) return 0
  return Math.min(100, Math.max(4, v * 100))
}

/** A heat cell at or above the near-limit share of capacity is a state (amber); everything below is shade only. */
export function heatHot(v: number): boolean {
  return v >= NEAR_LIMIT
}

const HOUR_MS = 3_600_000

/** The starts of the last `count` clock hours, oldest first, the last one being the hour that contains `now`. */
export function hourStarts(now: number, count = 24): number[] {
  const current = Math.floor(now / HOUR_MS) * HOUR_MS
  return Array.from({ length: count }, (_, i) => current - (count - 1 - i) * HOUR_MS)
}

/**
 * Averages samples into the given hours (the series is `Timestamp`/`Value` pairs as the history endpoint returns
 * them). An hour with no samples is `null`, never a false zero.
 */
export function hourlyAverage(
  samples: { Timestamp: string; Value: number }[] | null | undefined,
  hours: number[],
): (number | null)[] {
  const sums = new Map<number, { total: number; n: number }>()
  for (const s of samples ?? []) {
    const t = Date.parse(s.Timestamp)
    if (!Number.isFinite(t) || !Number.isFinite(s.Value)) continue
    const hour = Math.floor(t / HOUR_MS) * HOUR_MS
    const acc = sums.get(hour) ?? { total: 0, n: 0 }
    acc.total += s.Value
    acc.n++
    sums.set(hour, acc)
  }
  return hours.map((h) => {
    const acc = sums.get(h)
    return acc ? acc.total / acc.n : null
  })
}

/** "14:00" in the browser's local time for an hour start. */
export function hourLabel(ms: number): string {
  return `${String(new Date(ms).getHours()).padStart(2, '0')}:00`
}
