<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'

definePageMeta({ middleware: 'auth', layout: 'dashboard' })

interface WeeklyReview {
  week_start: string
  wins: string
  improvements: string
  focus: string
  created_at: string
  updated_at: string
}

const api = useApi()
const queryClient = useQueryClient()
const key = ['weekly-reviews']
const { data: reviews, isPending } = useQuery({
  queryKey: key,
  queryFn: () => api.get<WeeklyReview[]>('/weekly-reviews/'),
  staleTime: 60_000,
})

function mondayOf(date: Date): string {
  const day = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  day.setDate(day.getDate() - ((day.getDay() + 6) % 7))
  return `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, '0')}-${String(day.getDate()).padStart(2, '0')}`
}

const selectedWeek = ref(mondayOf(new Date()))
const wins = ref('')
const improvements = ref('')
const focus = ref('')
const saving = ref(false)
const panel = 'rounded-2xl border border-border bg-surface p-4 md:p-5'
const input =
  'min-h-32 w-full resize-y rounded-xl border border-border bg-bg p-3.5 text-sm outline-none transition-colors placeholder:text-muted focus:border-primary focus-visible:ring-2 focus-visible:ring-primary/30'
const weekOptions = computed(() => {
  const current = mondayOf(new Date())
  const recent = Array.from({ length: 12 }, (_, index) => {
    const date = new Date(`${current}T12:00:00`)
    date.setDate(date.getDate() - index * 7)
    return mondayOf(date)
  })
  return [
    ...new Set([...recent, ...(reviews.value ?? []).map((review) => review.week_start)]),
  ].sort((a, b) => b.localeCompare(a))
})

function loadWeek(): void {
  const saved = reviews.value?.find((review) => review.week_start === selectedWeek.value)
  wins.value = saved?.wins ?? ''
  improvements.value = saved?.improvements ?? ''
  focus.value = saved?.focus ?? ''
}

watch([selectedWeek, reviews], loadWeek, { immediate: true })

function weekLabel(week: string): string {
  return new Date(`${week}T12:00:00`).toLocaleDateString(undefined, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

function preview(text: string): string {
  const trimmed = text.trim()
  return trimmed.length > 150 ? `${trimmed.slice(0, 150)}…` : trimmed
}

function editReview(week: string): void {
  selectedWeek.value = week
  window.scrollTo({
    top: 0,
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
  })
}

async function saveReview(): Promise<void> {
  if (saving.value) return
  saving.value = true
  try {
    const saved = await api.put<WeeklyReview>('/weekly-reviews/', {
      week_start: selectedWeek.value,
      wins: wins.value,
      improvements: improvements.value,
      focus: focus.value,
    })
    queryClient.setQueryData<WeeklyReview[]>(key, (old = []) =>
      [saved, ...old.filter((item) => item.week_start !== saved.week_start)].sort((a, b) =>
        b.week_start.localeCompare(a.week_start),
      ),
    )
    toast.success('Weekly review saved')
  } catch (error) {
    const message = (error as { data?: { error?: { message?: string } } })?.data?.error?.message
    toast.error(message || 'Could not save review')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="space-y-4">
    <header>
      <h1 class="text-xl font-bold tracking-tight">Weekly review</h1>
      <p class="mt-1 text-sm text-muted">
        Reflect on your decisions and set one focus for the week ahead.
      </p>
    </header>

    <section :class="panel">
      <label for="review-week" class="block text-sm font-semibold">Review week</label>
      <select
        id="review-week"
        v-model="selectedWeek"
        class="mt-2 h-11 w-full max-w-xs rounded-xl border border-border bg-bg px-3.5 text-sm outline-none focus:border-primary focus-visible:ring-2 focus-visible:ring-primary/30"
      >
        <option v-for="week in weekOptions" :key="week" :value="week">
          Week of {{ weekLabel(week) }}
        </option>
      </select>
      <p v-if="isPending" class="mt-3 text-sm text-muted" role="status">Loading saved reviews…</p>
    </section>

    <form class="space-y-4" @submit.prevent="saveReview">
      <section :class="panel">
        <label for="review-wins" class="block text-sm font-semibold">What went well?</label>
        <p class="mt-1 text-sm text-muted">
          Think about preparation, patience, and decisions you want to repeat.
        </p>
        <textarea
          id="review-wins"
          v-model="wins"
          :class="[input, 'mt-3']"
          maxlength="5000"
          placeholder="What did you do well this week?"
        />
      </section>
      <section :class="panel">
        <label for="review-improvements" class="block text-sm font-semibold"
          >What would you improve?</label
        >
        <p class="mt-1 text-sm text-muted">
          Describe a decision or habit you want to handle differently.
        </p>
        <textarea
          id="review-improvements"
          v-model="improvements"
          :class="[input, 'mt-3']"
          maxlength="5000"
          placeholder="What did you learn from this week?"
        />
      </section>
      <section :class="panel">
        <label for="review-focus" class="block text-sm font-semibold"
          >What is your focus for next week?</label
        >
        <textarea
          id="review-focus"
          v-model="focus"
          :class="[input, 'mt-3']"
          maxlength="5000"
          placeholder="Choose one process goal to keep in mind."
        />
      </section>
      <button
        type="submit"
        class="inline-flex h-11 items-center rounded-xl bg-primary px-5 text-sm font-semibold text-on-primary hover:opacity-90 disabled:cursor-wait disabled:opacity-60"
        :disabled="saving || isPending"
      >
        {{ saving ? 'Saving…' : 'Save review' }}
      </button>
    </form>

    <section :class="panel" aria-labelledby="saved-reviews-heading">
      <div class="flex flex-wrap items-baseline justify-between gap-2">
        <h2 id="saved-reviews-heading" class="text-base font-semibold">Saved reviews</h2>
        <span class="text-sm text-muted"
          >{{ reviews?.length ?? 0 }}
          {{ (reviews?.length ?? 0) === 1 ? 'review' : 'reviews' }}</span
        >
      </div>

      <p v-if="isPending" class="mt-4 text-sm text-muted" role="status">Loading review history…</p>
      <p
        v-else-if="!reviews?.length"
        class="mt-4 rounded-xl border border-dashed border-border px-4 py-8 text-center text-sm text-muted"
      >
        Your saved weekly reviews will appear here.
      </p>
      <div v-else class="mt-3 space-y-3">
        <details
          v-for="review in reviews"
          :key="review.week_start"
          class="rounded-xl border border-border bg-bg p-4"
        >
          <summary class="cursor-pointer list-none">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0 flex-1">
                <h3 class="font-semibold">Week of {{ weekLabel(review.week_start) }}</h3>
                <p class="mt-1 text-xs text-muted">
                  Saved {{ new Date(review.updated_at).toLocaleDateString() }}
                </p>
                <p v-if="preview(review.wins)" class="mt-3 text-sm text-muted">
                  <span class="font-medium text-text">Went well:</span> {{ preview(review.wins) }}
                </p>
                <p v-else-if="preview(review.improvements)" class="mt-3 text-sm text-muted">
                  <span class="font-medium text-text">Improve:</span>
                  {{ preview(review.improvements) }}
                </p>
                <p v-else class="mt-3 text-sm text-muted">
                  <span class="font-medium text-text">Focus:</span> {{ preview(review.focus) }}
                </p>
              </div>
              <span class="text-xs font-semibold text-primary">Open review</span>
            </div>
          </summary>

          <div class="mt-4 space-y-4 border-t border-border pt-4">
            <div
              v-for="section in [
                { label: 'What went well', value: review.wins },
                { label: 'What would you improve', value: review.improvements },
                { label: 'Focus for next week', value: review.focus },
              ]"
              :key="section.label"
            >
              <h4 class="text-sm font-semibold">{{ section.label }}</h4>
              <p class="mt-1 whitespace-pre-wrap text-sm text-muted">
                {{ section.value || 'No answer saved.' }}
              </p>
            </div>
            <button
              type="button"
              class="inline-flex h-10 items-center rounded-lg border border-border bg-surface px-4 text-sm font-semibold hover:border-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              @click="editReview(review.week_start)"
            >
              Edit this review
            </button>
          </div>
        </details>
      </div>
    </section>
  </div>
</template>
