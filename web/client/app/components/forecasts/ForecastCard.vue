<script setup lang="ts">
import { toast } from 'vue-sonner'
import type { PublicForecast } from '~/types/forecast'
import { forecastDayLabel } from '~/utils/forecastDates'

const props = defineProps<{ forecast: PublicForecast; detail?: boolean }>()
const router = useRouter()
async function share(): Promise<void> {
  const url = new URL(router.resolve(`/forecasts/${props.forecast.id}`).href, window.location.origin).href
  try {
    if (navigator.share) {
      await navigator.share({ title: props.forecast.title, url })
      return
    }
    await navigator.clipboard.writeText(url)
    toast.success('Forecast link copied')
  } catch (error) {
    if (!(error instanceof Error && error.name === 'AbortError'))
      toast.error('Could not share this forecast')
  }
}
</script>

<template>
  <article class="space-y-4 rounded-2xl border border-border bg-surface p-4 md:p-6">
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-3">
        <LayoutUserlayoutUserAvatar :name="forecast.publisher" :src="forecast.avatar" :size="42" />
        <div class="min-w-0">
          <p class="truncate text-sm font-semibold">{{ forecast.publisher }}</p>
          <p class="text-xs text-muted">{{ forecastDayLabel(forecast.published_at) }}</p>
        </div>
      </div>
      <span class="rounded-full border border-border bg-bg px-3 py-1.5 text-xs font-semibold">
        {{ forecast.pair }} · <span class="capitalize text-muted">{{ forecast.direction }}</span>
      </span>
    </header>
    <div class="space-y-2">
      <h2 class="text-lg font-bold">
        <NuxtLink v-if="!detail" :to="`/forecasts/${forecast.id}`" class="hover:text-primary">{{ forecast.title }}</NuxtLink>
        <template v-else>{{ forecast.title }}</template>
      </h2>
      <p class="whitespace-pre-wrap break-words text-sm text-muted">{{ forecast.reasoning }}</p>
      <template v-if="detail">
        <p v-if="forecast.confirmation" class="whitespace-pre-wrap text-sm"><strong>Confirmation</strong> · {{ forecast.confirmation }}</p>
        <p v-if="forecast.invalidation" class="whitespace-pre-wrap text-sm"><strong>Invalidation</strong> · {{ forecast.invalidation }}</p>
        <p class="text-xs text-muted">Timeframe · {{ forecast.timeframe }}</p>
      </template>
    </div>
    <div v-if="forecast.images.length" class="space-y-2">
      <img
        v-for="(image, index) in detail ? forecast.images : forecast.images.slice(0, 1)"
        :key="image" :src="image" :alt="`${forecast.pair} chart ${index + 1}`"
        class="max-h-[32rem] w-full rounded-xl bg-bg object-contain" loading="lazy"
      >
      <NuxtLink v-if="!detail && forecast.images.length > 1" :to="`/forecasts/${forecast.id}`" class="text-xs text-primary">
        View all {{ forecast.images.length }} images
      </NuxtLink>
    </div>
    <footer class="flex items-center justify-between border-t border-border pt-3 text-sm text-muted">
      <NuxtLink :to="`/forecasts/${forecast.id}#comments`" class="rounded-lg px-2 py-1 hover:text-primary">
        Comment · {{ forecast.comment_count }}
      </NuxtLink>
      <button type="button" class="rounded-lg px-2 py-1 hover:text-primary" @click="share">Share</button>
    </footer>
  </article>
</template>
