<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import type { PublicForecast } from '~/types/forecast'

const api = useApi()
const { data, isPending, isError } = useQuery({
  queryKey: ['public-forecasts', 'home'],
  queryFn: () => api.get<PublicForecast[]>('/public/forecasts?limit=3'),
  staleTime: 60_000,
})
</script>

<template>
  <section class="mx-auto w-full max-w-6xl px-4 pt-16 md:px-6" aria-labelledby="forecast-title">
    <div class="mb-5 flex items-end justify-between gap-4">
      <div>
        <p class="text-xs font-semibold uppercase tracking-wide text-primary">Community</p>
        <h2 id="forecast-title" class="text-2xl font-bold tracking-tight">Latest forecasts</h2>
        <p class="mt-1 text-sm text-muted">Market views shared by traders.</p>
      </div>
      <NuxtLink to="/forecasts" class="shrink-0 text-sm font-medium text-primary hover:underline">View all</NuxtLink>
    </div>
    <p v-if="isPending" class="text-sm text-muted">Loading forecasts…</p>
    <p v-else-if="isError" class="text-sm text-muted">Forecasts could not be loaded.</p>
    <div v-else-if="data?.length" class="grid gap-4 lg:grid-cols-3">
      <ForecastsForecastCard v-for="forecast in data" :key="forecast.id" :forecast="forecast" />
    </div>
    <p v-else class="rounded-2xl border border-border bg-surface p-8 text-center text-sm text-muted">No public forecasts yet.</p>
  </section>
</template>
