<script setup lang="ts">
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import type { PublicForecast } from '~/types/forecast'

definePageMeta({ layout: 'public' })
usePageSeo('Market forecasts', 'Browse market forecasts shared by the trading community.')
const api = useApi()
const route = useRoute()
const router = useRouter()
const page = computed(() => Math.max(0, (Number.parseInt(String(route.query.page ?? '1'), 10) || 1) - 1))
const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => ['public-forecasts', 'list', page.value]),
  queryFn: () => api.get<PublicForecast[]>(`/public/forecasts?limit=13&offset=${page.value * 12}`),
  placeholderData: keepPreviousData,
  staleTime: 60_000,
})
function goToPage(index: number): void {
  router.push({ query: index > 0 ? { page: String(index + 1) } : {} })
}
</script>

<template>
  <main class="mx-auto w-full max-w-4xl space-y-5 px-4 pb-16 pt-10 md:px-6 md:pt-16">
    <header>
      <p class="text-xs font-semibold uppercase tracking-wide text-primary">Community</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight md:text-4xl">Market forecasts</h1>
      <p class="mt-2 text-sm text-muted">Market analysis published by the Ctemz Journal community.</p>
    </header>
    <p v-if="isPending" class="text-sm text-muted">Loading forecasts…</p>
    <div v-else-if="isError" class="space-y-2 text-sm"><p>Could not load forecasts.</p><button class="text-primary" @click="refetch()">Retry</button></div>
    <p v-else-if="!data?.length" class="rounded-2xl border border-border bg-surface p-8 text-center text-sm text-muted">No public forecasts yet.</p>
    <ForecastsForecastCard v-for="forecast in (data ?? []).slice(0, 12)" v-else :key="forecast.id" :forecast="forecast" />
    <div v-if="page > 0 || (data?.length ?? 0) > 12" class="flex justify-between">
      <button class="rounded-xl border border-border px-4 py-2 text-sm disabled:opacity-50" :disabled="page === 0" @click="goToPage(page - 1)">Previous</button>
      <button class="rounded-xl border border-border px-4 py-2 text-sm disabled:opacity-50" :disabled="(data?.length ?? 0) <= 12" @click="goToPage(page + 1)">Next</button>
    </div>
  </main>
</template>
