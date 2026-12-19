<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import { forecastDayLabel } from '~/utils/forecastDates'

definePageMeta({ middleware: 'admin', layout: 'admin' })
interface AdminForecast {
  id: string
  title: string
  publisher: string
  is_public: boolean
  moderation_status: 'visible' | 'hidden' | 'deleted'
  created_at: string
  reasoning: string
}
const api = useApi()
const client = useQueryClient()
const page = ref(0)
const busy = ref(false)
const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => ['admin', 'forecasts', page.value]),
  queryFn: () => api.get<AdminForecast[]>(`/admin/forecasts?limit=21&offset=${page.value * 20}`),
})
async function moderate(id: string, action: 'hide' | 'delete' | 'restore'): Promise<void> {
  if (busy.value) return
  if (action === 'delete' && !window.confirm('Remove this forecast from public view? It can be restored here.')) return
  busy.value = true
  try {
    await api.patch(`/admin/forecasts/${id}`, { action })
    await client.invalidateQueries({ queryKey: ['admin', 'forecasts'] })
    await client.invalidateQueries({ queryKey: ['public-forecasts'] })
    await client.invalidateQueries({ queryKey: ['forecast-journal'] })
    toast.success('Moderation updated')
  } catch {
    toast.error('Could not update forecast')
  } finally {
    busy.value = false
  }
}
const button = 'rounded-xl border border-border px-3 py-2 text-sm font-medium disabled:opacity-50'
</script>

<template>
  <div class="space-y-4">
    <header>
      <h1 class="text-xl font-bold">Forecast moderation</h1>
      <p class="mt-1 text-sm text-muted">Manage published and moderated forecasts. Restoring respects the publisher’s visibility setting.</p>
    </header>
    <p v-if="isPending" class="text-sm text-muted">Loading forecasts…</p>
    <div v-else-if="isError"><p>Could not load forecasts.</p><button :class="button" @click="refetch()">Retry</button></div>
    <p v-else-if="!data?.length" class="text-sm text-muted">No forecasts to moderate.</p>
    <article v-for="entry in (data ?? []).slice(0, 20)" v-else :key="entry.id" class="space-y-3 rounded-2xl border border-border bg-surface p-4">
      <h2 class="font-semibold">{{ entry.title }}</h2>
      <p class="text-xs text-muted">{{ entry.publisher }} · {{ forecastDayLabel(entry.created_at) }} · {{ entry.moderation_status }}</p>
      <p class="whitespace-pre-wrap break-words text-sm">{{ entry.reasoning }}</p>
      <div class="flex flex-wrap gap-2">
        <button v-if="entry.moderation_status === 'visible'" :class="button" :disabled="busy" @click="moderate(entry.id, 'hide')">Hide</button>
        <button v-if="entry.moderation_status !== 'deleted'" :class="button" :disabled="busy" @click="moderate(entry.id, 'delete')">Delete</button>
        <button v-if="entry.moderation_status !== 'visible'" :class="button" :disabled="busy" @click="moderate(entry.id, 'restore')">Publish back</button>
      </div>
    </article>
    <div v-if="page || (data?.length ?? 0) > 20" class="flex justify-between">
      <button :class="button" :disabled="!page" @click="page--">Previous</button>
      <button :class="button" :disabled="(data?.length ?? 0) <= 20" @click="page++">Next</button>
    </div>
  </div>
</template>
