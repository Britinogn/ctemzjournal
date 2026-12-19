<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import type { Forecast, ForecastOutcome } from '~/types/forecast'
import { forecastCountdown, forecastDayLabel } from '~/utils/forecastDates'

definePageMeta({ middleware: 'auth', layout: 'dashboard' })
const api = useApi()
const client = useQueryClient()
const page = ref(0)
const status = ref('')
const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => ['forecast-journal', status.value, page.value]),
  queryFn: () => api.get<Forecast[]>(`/forecast-journal/?limit=21&offset=${page.value * 20}&status=${status.value}`),
  refetchInterval: 60_000,
})
const editing = ref(false)
const selected = ref<Forecast | null>(null)
const reviewId = ref('')
const outcome = ref<ForecastOutcome>('mixed')
const notes = ref('')
const busy = ref(false)
watch(status, () => { page.value = 0 })

function edit(entry: Forecast | null): void {
  selected.value = entry
  editing.value = true
}
async function saved(): Promise<void> {
  editing.value = false
  selected.value = null
  page.value = 0
  await client.invalidateQueries({ queryKey: ['forecast-journal'] })
  await client.invalidateQueries({ queryKey: ['public-forecasts'] })
}
async function visibility(entry: Forecast): Promise<void> {
  if (busy.value) return
  busy.value = true
  try {
    await api.patch(`/forecast-journal/${entry.id}/visibility`, { is_public: !entry.is_public })
    await client.invalidateQueries({ queryKey: ['forecast-journal'] })
    await client.invalidateQueries({ queryKey: ['public-forecasts'] })
    toast.success(entry.is_public ? 'Forecast is private' : 'Forecast published')
  } catch {
    toast.error('Could not change visibility')
  } finally {
    busy.value = false
  }
}
async function review(): Promise<void> {
  if (!reviewId.value || busy.value) return
  busy.value = true
  try {
    await api.patch(`/forecast-journal/${reviewId.value}/review`, { outcome: outcome.value, notes: notes.value })
    reviewId.value = ''
    notes.value = ''
    await client.invalidateQueries({ queryKey: ['forecast-journal'] })
    toast.success('Review saved')
  } catch {
    toast.error('Could not save review')
  } finally {
    busy.value = false
  }
}
const panel = 'rounded-2xl border border-border bg-surface p-4 md:p-5'
const button = 'rounded-xl border border-border bg-bg px-3 py-2 text-sm font-medium disabled:opacity-50'
</script>

<template>
  <div class="space-y-5">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold tracking-tight">Forecast journal</h1>
        <p class="mt-1 text-sm text-muted">Create, publish and review your forecasts.</p>
      </div>
      <button v-if="!editing" type="button" class="rounded-xl bg-primary px-4 py-2.5 text-sm font-semibold text-on-primary" @click="edit(null)">Add forecast</button>
    </header>
    <ForecastsForecastEditor v-if="editing" :key="selected?.id ?? 'new'" :initial="selected" @cancel="editing = false" @saved="saved" />
    <section :class="[panel, 'space-y-4']">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="font-semibold">Your forecasts</h2>
        <select v-model="status" aria-label="Filter by status" class="rounded-xl border border-border bg-bg px-3 py-2 text-sm">
          <option value="">All statuses</option>
          <option value="active">Active</option>
          <option value="awaiting_review">Awaiting review</option>
          <option value="reviewed">Reviewed</option>
        </select>
      </div>
      <p v-if="isPending" class="text-sm text-muted">Loading forecasts…</p>
      <div v-else-if="isError" class="text-sm"><p>Could not load forecasts.</p><button :class="button" @click="refetch()">Retry</button></div>
      <p v-else-if="!data?.length" class="text-sm text-muted">No forecasts yet.</p>
      <article v-for="entry in (data ?? []).slice(0, 20)" v-else :key="entry.id" class="space-y-3 rounded-xl border border-border bg-bg p-4">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div>
            <h3 class="font-semibold">{{ entry.title || entry.pair + ' forecast' }}</h3>
            <p class="text-xs text-muted">{{ entry.pair }} · {{ entry.timeframe }} · {{ forecastDayLabel(entry.created_at) }}</p>
          </div>
          <span class="rounded-full border border-border px-2.5 py-1 text-xs text-muted">
            {{ entry.moderation_status !== 'visible' ? entry.moderation_status : entry.is_public ? 'Public' : 'Private' }}
          </span>
        </div>
        <p class="whitespace-pre-wrap break-words text-sm">{{ entry.reasoning }}</p>
        <p class="text-xs text-muted">{{ forecastCountdown(entry.expires_at) }} · {{ entry.status.replace('_', ' ') }}</p>
        <div v-if="entry.moderation_status !== 'deleted'" class="flex flex-wrap gap-2">
          <button :class="button" @click="edit(entry)">Edit</button>
          <button :class="button" :disabled="busy" @click="visibility(entry)">{{ entry.is_public ? 'Make private' : 'Publish' }}</button>
          <button v-if="entry.status === 'awaiting_review'" :class="button" @click="reviewId = entry.id; outcome = 'mixed'; notes = ''">Review</button>
        </div>
        <p v-if="entry.status === 'reviewed'" class="whitespace-pre-wrap text-sm text-muted">Outcome · {{ entry.outcome }} — {{ entry.review_notes }}</p>
        <form v-if="reviewId === entry.id" class="space-y-2" @submit.prevent="review">
          <select v-model="outcome" aria-label="Outcome" class="rounded-lg border border-border bg-surface p-2 text-sm">
            <option value="matched">Matched expectation</option>
            <option value="invalidated">Invalidated</option>
            <option value="mixed">Mixed</option>
          </select>
          <textarea v-model="notes" required maxlength="5000" placeholder="What did you learn?" class="w-full rounded-lg border border-border bg-surface p-2 text-sm" />
          <button :class="button" :disabled="busy">Save review</button>
          <button type="button" :class="button" @click="reviewId = ''">Cancel</button>
        </form>
      </article>
      <div v-if="page || (data?.length ?? 0) > 20" class="flex justify-between">
        <button :class="button" :disabled="!page" @click="page--">Previous</button>
        <button :class="button" :disabled="(data?.length ?? 0) <= 20" @click="page++">Next</button>
      </div>
    </section>
  </div>
</template>
