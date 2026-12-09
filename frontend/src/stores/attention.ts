import { defineStore } from 'pinia'
import { useEventSource } from '@/composables/useEventSource'
import type { AttentionData } from '@/types/api'

/**
 * One subscription for the whole app, like the cluster store: the app bar's badge and the
 * Needs-attention panel read the same ranked list the backend publishes (SPECS.md §9.2).
 */
export const useAttentionStore = defineStore('attention', () => {
  const { data } = useEventSource<AttentionData>('/api/v1/stream/attention')
  return { attention: data }
})
