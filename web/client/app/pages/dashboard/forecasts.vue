<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'

definePageMeta({ middleware: 'auth', layout: 'dashboard' })

type Direction = 'bullish' | 'bearish' | 'uncertain'
type Outcome = 'matched' | 'invalidated' | 'mixed'
interface Forecast {
  id: string
  pair: string
  direction: Direction
  timeframe: string
  reasoning: string
  confirmation: string
  invalidation: string
  expires_at: string
  outcome: Outcome | null
  review_notes: string
  reviewed_at: string | null
  created_at: string
  status: 'active' | 'awaiting_review' | 'reviewed'
}

const api = useApi()
const queryClient = useQueryClient()
const timeframes = ['M15', 'H1', 'H4', 'D1', 'W1']
const statusLabels = { active: 'Active', awaiting_review: 'Awaiting review', reviewed: 'Reviewed' }
const statusFilter = ref('')
const timeframeFilter = ref('')
const pairInput = ref('')
const pairFilter = ref('')
const page = ref(0)
const pageSize = 20
const queryKey = computed(() => [
  'forecast-journal',
  statusFilter.value,
  timeframeFilter.value,
  pairFilter.value,
  page.value,
])
const { data, isPending, isError, isFetching, refetch } = useQuery({
  queryKey,
  queryFn: () => {
    const params = new URLSearchParams({
      limit: String(pageSize + 1),
      offset: String(page.value * pageSize),
    })
    if (statusFilter.value) params.set('status', statusFilter.value)
    if (timeframeFilter.value) params.set('timeframe', timeframeFilter.value)
    if (pairFilter.value) params.set('pair', pairFilter.value)
    return api.get<Forecast[]>(`/forecast-journal/?${params}`)
  },
  refetchInterval: 60_000,
})
const entries = computed(() => (data.value ?? []).slice(0, pageSize))
const hasNext = computed(() => (data.value?.length ?? 0) > pageSize)
watch([statusFilter, timeframeFilter, pairFilter], () => {
  page.value = 0
})

function applyPair(): void {
  pairFilter.value = pairInput.value.trim().toUpperCase()
  pairInput.value = pairFilter.value
}

function clearPair(): void {
  pairInput.value = ''
  pairFilter.value = ''
}

const showForm = ref(false)
const saving = ref(false)
const form = reactive({
  pair: '',
  direction: 'uncertain' as Direction,
  timeframe: 'H1',
  reasoning: '',
  confirmation: '',
  invalidation: '',
  expires: '',
})
const reviewId = ref<string | null>(null)
const reviewOutcome = ref<Outcome>('mixed')
const reviewNotes = ref('')
const reviewing = ref(false)

async function createForecast(): Promise<void> {
  if (saving.value) return
  const expiry = new Date(form.expires)
  if (!Number.isFinite(expiry.getTime()) || expiry.getTime() <= Date.now()) {
    toast.error('Choose a future review time')
    return
  }
  saving.value = true
  try {
    await api.post<Forecast>('/forecast-journal/', {
      pair: form.pair.trim().toUpperCase(),
      direction: form.direction,
      timeframe: form.timeframe,
      reasoning: form.reasoning,
      confirmation: form.confirmation,
      invalidation: form.invalidation,
      expires_at: expiry.toISOString(),
    })
    Object.assign(form, {
      pair: '',
      direction: 'uncertain',
      timeframe: 'H1',
      reasoning: '',
      confirmation: '',
      invalidation: '',
      expires: '',
    })
    showForm.value = false
    statusFilter.value = ''
    timeframeFilter.value = ''
    pairFilter.value = ''
    pairInput.value = ''
    page.value = 0
    await queryClient.invalidateQueries({ queryKey: ['forecast-journal'] })
    toast.success('Forecast saved')
  } catch {
    toast.error('Could not save forecast. Check the fields and try again.')
  } finally {
    saving.value = false
  }
}

function startReview(id: string): void {
  reviewId.value = id
  reviewOutcome.value = 'mixed'
  reviewNotes.value = ''
}

async function saveReview(): Promise<void> {
  if (!reviewId.value || reviewing.value) return
  reviewing.value = true
  try {
    await api.patch<Forecast>(`/forecast-journal/${reviewId.value}/review`, {
      outcome: reviewOutcome.value,
      notes: reviewNotes.value,
    })
    reviewId.value = null
    await queryClient.invalidateQueries({ queryKey: ['forecast-journal'] })
    toast.success('Forecast review saved')
  } catch {
    toast.error('Could not save review. Refresh and try again.')
  } finally {
    reviewing.value = false
  }
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

const panel = 'rounded-2xl border border-border bg-surface p-4 md:p-5'
const field =
  'w-full rounded-xl border border-border bg-bg px-3.5 py-2.5 text-sm outline-none focus:border-primary focus-visible:ring-2 focus-visible:ring-primary/30'
const primary =
  'rounded-xl bg-primary px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50'
const secondary =
  'rounded-xl border border-border bg-bg px-4 py-2.5 text-sm font-medium disabled:opacity-50'
</script>

<template>
  <div class="space-y-5">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold tracking-tight">Forecast journal</h1>
        <p class="mt-1 text-sm text-muted">
          Record your market expectations and review them after the chosen time. Entries are private
          to your account.
        </p>
      </div>
      <button type="button" :class="primary" @click="showForm = !showForm">
        {{ showForm ? 'Close form' : 'Add forecast' }}
      </button>
    </header>

    <form v-if="showForm" :class="[panel, 'space-y-4']" @submit.prevent="createForecast">
      <h2 class="font-semibold">New forecast</h2>
      <div class="grid gap-4 sm:grid-cols-3">
        <label class="space-y-1.5 text-sm font-medium">
          <span>Market pair</span>
          <input v-model="form.pair" :class="field" required maxlength="21" placeholder="EUR/USD" />
        </label>
        <label class="space-y-1.5 text-sm font-medium">
          <span>Expected direction</span>
          <select v-model="form.direction" :class="field">
            <option value="bullish">Bullish</option>
            <option value="bearish">Bearish</option>
            <option value="uncertain">Uncertain</option>
          </select>
        </label>
        <label class="space-y-1.5 text-sm font-medium">
          <span>Timeframe</span>
          <select v-model="form.timeframe" :class="field">
            <option v-for="item in timeframes" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
      <label class="block space-y-1.5 text-sm font-medium">
        <span>Why do you expect this?</span>
        <textarea v-model="form.reasoning" :class="field" rows="4" maxlength="5000" required />
      </label>
      <div class="grid gap-4 sm:grid-cols-2">
        <label class="space-y-1.5 text-sm font-medium">
          <span>What would confirm it?</span>
          <textarea v-model="form.confirmation" :class="field" rows="3" maxlength="5000" />
        </label>
        <label class="space-y-1.5 text-sm font-medium">
          <span>What would invalidate it?</span>
          <textarea v-model="form.invalidation" :class="field" rows="3" maxlength="5000" />
        </label>
      </div>
      <label class="block space-y-1.5 text-sm font-medium">
        <span>Review after (your local time)</span>
        <input v-model="form.expires" :class="field" type="datetime-local" required />
      </label>
      <button type="submit" :class="primary" :disabled="saving">
        {{ saving ? 'Saving…' : 'Save forecast' }}
      </button>
    </form>

    <section :class="[panel, 'space-y-4']">
      <h2 class="font-semibold">Forecast history</h2>
      <div class="grid gap-3 sm:grid-cols-2">
        <label class="space-y-1.5 text-sm font-medium">
          <span>Status</span>
          <select v-model="statusFilter" :class="field">
            <option value="">All statuses</option>
            <option v-for="(label, value) in statusLabels" :key="value" :value="value">
              {{ label }}
            </option>
          </select>
        </label>
        <label class="space-y-1.5 text-sm font-medium">
          <span>Timeframe</span>
          <select v-model="timeframeFilter" :class="field">
            <option value="">All timeframes</option>
            <option v-for="item in timeframes" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
      <form class="flex gap-2" @submit.prevent="applyPair">
        <input
          v-model="pairInput"
          :class="field"
          maxlength="21"
          aria-label="Filter by market pair"
          placeholder="Filter by pair, e.g. EUR/USD"
        />
        <button type="submit" :class="secondary">Apply</button>
        <button
          v-if="pairFilter"
          type="button"
          :class="secondary"
          @click="clearPair"
        >
          Clear
        </button>
      </form>
      <p v-if="isPending" role="status" class="text-sm text-muted">Loading forecasts…</p>
      <div v-else-if="isError" role="alert" class="space-y-2 text-sm">
        <p>Could not load forecasts. Check your filters or try again.</p>
        <button type="button" :class="secondary" @click="refetch()">Retry</button>
      </div>
      <p v-else-if="!entries.length" class="text-sm text-muted">No forecasts match this view.</p>
      <article
        v-for="entry in entries"
        v-else
        :key="entry.id"
        class="space-y-3 rounded-xl border border-border bg-bg p-4"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="font-semibold">{{ entry.pair }} · {{ entry.timeframe }}</h3>
          <span class="rounded-full border border-border px-2.5 py-1 text-xs text-muted">{{
            statusLabels[entry.status]
          }}</span>
        </div>
        <p class="text-sm capitalize">{{ entry.direction }}</p>
        <p class="whitespace-pre-wrap break-words text-sm">{{ entry.reasoning }}</p>
        <p v-if="entry.confirmation" class="whitespace-pre-wrap break-words text-sm">
          <strong>Confirmation</strong> · {{ entry.confirmation }}
        </p>
        <p v-if="entry.invalidation" class="whitespace-pre-wrap break-words text-sm">
          <strong>Invalidation</strong> · {{ entry.invalidation }}
        </p>
        <p class="text-xs text-muted">Review after {{ formatDate(entry.expires_at) }}</p>
        <div
          v-if="entry.status === 'reviewed'"
          class="space-y-1 border-t border-border pt-3 text-sm"
        >
          <p class="font-medium capitalize">Outcome · {{ entry.outcome }}</p>
          <p class="whitespace-pre-wrap break-words text-muted">{{ entry.review_notes }}</p>
        </div>
        <form
          v-else-if="reviewId === entry.id"
          class="space-y-3 border-t border-border pt-3"
          @submit.prevent="saveReview"
        >
          <label class="block space-y-1.5 text-sm font-medium">
            <span>Outcome</span>
            <select v-model="reviewOutcome" :class="field">
              <option value="matched">Matched expectation</option>
              <option value="invalidated">Invalidated</option>
              <option value="mixed">Mixed</option>
            </select>
          </label>
          <label class="block space-y-1.5 text-sm font-medium">
            <span>What did you learn?</span>
            <textarea v-model="reviewNotes" :class="field" rows="3" maxlength="5000" required />
          </label>
          <div class="flex gap-2">
            <button type="submit" :class="primary" :disabled="reviewing">Save review</button>
            <button type="button" :class="secondary" @click="reviewId = null">Cancel</button>
          </div>
        </form>
        <button
          v-else-if="entry.status === 'awaiting_review'"
          type="button"
          :class="secondary"
          @click="startReview(entry.id)"
        >
          Review forecast
        </button>
      </article>
      <div v-if="page > 0 || hasNext" class="flex items-center justify-between gap-2">
        <button
          type="button"
          :class="secondary"
          :disabled="page === 0 || isFetching"
          @click="page--"
        >
          Previous
        </button>
        <span class="text-sm text-muted">Page {{ page + 1 }}</span>
        <button type="button" :class="secondary" :disabled="!hasNext || isFetching" @click="page++">
          Next
        </button>
      </div>
    </section>
  </div>
</template>
