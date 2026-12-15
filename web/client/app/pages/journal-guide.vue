<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import type { SupabaseClient } from '@supabase/supabase-js'
import { meKey, siteSettingsKey, type Profile, type PublicSettings } from '~/types'

definePageMeta({ layout: 'public' })

const api = useApi()
const { $supabase } = useNuxtApp() as unknown as { $supabase: SupabaseClient }
const { data: settings } = useQuery({
  queryKey: siteSettingsKey(),
  queryFn: () => api.get<PublicSettings>('/public/site-settings'),
  staleTime: 30 * 60_000,
})
const hasSession = ref(false)
onMounted(async () => {
  const {
    data: { session },
  } = await $supabase.auth.getSession()
  hasSession.value = !!session
})
const { data: me } = useQuery({
  queryKey: meKey(),
  queryFn: () => api.get<Profile>('/me'),
  enabled: hasSession,
  retry: false,
  staleTime: 5 * 60_000,
})
const journalAction = computed(() => {
  if (me.value)
    return { to: me.value.Role === 'admin' ? '/admin' : '/dashboard', label: 'Open your journal' }
  if (settings.value?.allow_signups ?? true)
    return { to: '/auth/signup', label: 'Start your journal' }
  return { to: '/auth/login', label: 'Log in to your journal' }
})

usePageSeo(
  'Trading Journal Guide',
  'Learn what to record in a trading journal, how to review decisions, and how Ctemz Journal helps you keep that history together.',
)

const tradeSections = [
  {
    number: '01',
    title: 'Describe the trade',
    prompt: 'What did you trade, and what were you looking for?',
    details: [
      'Pair and direction',
      'Timeframe and setup',
      'Entry, stop loss, and target',
      'A chart screenshot for context',
    ],
  },
  {
    number: '02',
    title: 'Record the plan and risk',
    prompt: 'What was your plan before the outcome was known?',
    details: [
      'Position size and planned risk',
      'What would invalidate the idea',
      'Whether you followed your rules',
      'Any emotion or behaviour you noticed',
    ],
  },
  {
    number: '03',
    title: 'Write the review',
    prompt: 'What happened, and what will you take from it?',
    details: [
      'The result and exit',
      'What matched your plan',
      'What you would change next time',
      'One lesson worth remembering',
    ],
  },
]

const reviewPrompts = [
  'Did I follow the plan I wrote before entering?',
  'Was the risk within the limit I had set?',
  'What did I notice about my decision or emotions?',
  'What is one specific thing I want to repeat or change?',
]
</script>

<template>
  <main class="flex-1 pb-16">
    <header class="mx-auto max-w-4xl px-4 pb-10 pt-12 text-center md:px-6 md:pb-14 md:pt-20">
      <p class="text-xs font-semibold uppercase tracking-wide text-primary">The trading journal</p>
      <h1 class="mt-3 text-balance text-4xl font-extrabold tracking-tight md:text-5xl">
        Record the decision behind the trade.
      </h1>
      <p class="mx-auto mt-4 max-w-2xl text-pretty text-base leading-relaxed text-muted md:text-lg">
        A useful journal keeps the plan, the experience, and the review together. That gives you
        something more reliable to learn from than memory alone.
      </p>
    </header>

    <section class="mx-auto w-full max-w-6xl px-4 md:px-6" aria-labelledby="guide-steps-title">
      <div class="mb-5 max-w-2xl">
        <p class="text-xs font-semibold uppercase tracking-wide text-primary">
          A practical structure
        </p>
        <h2 id="guide-steps-title" class="mt-1 text-2xl font-bold tracking-tight md:text-3xl">
          What to write down
        </h2>
        <p class="mt-2 text-sm leading-relaxed text-muted md:text-base">
          You do not need a long essay for every trade. Capture enough detail to understand your
          choice later.
        </p>
      </div>

      <ol class="grid gap-4 md:grid-cols-3">
        <li
          v-for="section in tradeSections"
          :key="section.number"
          class="rounded-2xl border border-border bg-surface p-5 md:p-6"
        >
          <p class="text-xs font-bold tracking-wide text-primary">{{ section.number }}</p>
          <h3 class="mt-2 text-lg font-bold">{{ section.title }}</h3>
          <p class="mt-2 text-sm text-muted">{{ section.prompt }}</p>
          <ul class="mt-4 space-y-2 text-sm">
            <li v-for="detail in section.details" :key="detail" class="flex items-start gap-2.5">
              <span class="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-primary" aria-hidden="true" />
              <span>{{ detail }}</span>
            </li>
          </ul>
        </li>
      </ol>
    </section>

    <section
      class="mx-auto mt-14 grid w-full max-w-6xl gap-8 px-4 md:mt-20 md:grid-cols-2 md:items-start md:px-6"
      aria-labelledby="sample-title"
    >
      <div>
        <p class="text-xs font-semibold uppercase tracking-wide text-primary">Example entry</p>
        <h2 id="sample-title" class="mt-1 text-2xl font-bold tracking-tight md:text-3xl">
          Separate the plan from the outcome
        </h2>
        <p class="mt-3 text-sm leading-relaxed text-muted md:text-base">
          The example below is fictional. Its purpose is to show the kind of context that can make a
          trade easier to review later.
        </p>
        <p class="mt-3 text-sm leading-relaxed text-muted md:text-base">
          Write the plan before you know the result. After the trade closes, add what happened and
          whether you followed that plan. This helps keep hindsight from rewriting what you
          originally saw.
        </p>
      </div>

      <article
        class="overflow-hidden rounded-2xl border border-border bg-surface"
        aria-label="Fictional example trade journal entry"
      >
        <div class="flex items-center justify-between border-b border-border px-4 py-3">
          <div>
            <p class="text-sm font-bold">EUR/USD · Long · H1</p>
            <p class="mt-0.5 text-xs text-muted">Fictional sample trade</p>
          </div>
          <span class="rounded-full bg-primary/10 px-2.5 py-1 text-xs font-semibold text-primary"
            >Example</span
          >
        </div>
        <div class="space-y-4 p-4">
          <div>
            <h3 class="text-xs font-semibold uppercase tracking-wide text-muted">
              Plan before entry
            </h3>
            <p class="mt-1.5 text-sm leading-relaxed">
              Wait for price to retest the marked level. The idea is invalid if price closes below
              it. Risk stays at the amount planned before entry.
            </p>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="rounded-xl bg-bg p-3">
              <p class="text-xs text-muted">Setup</p>
              <p class="mt-1 text-sm font-semibold">Retest</p>
            </div>
            <div class="rounded-xl bg-bg p-3">
              <p class="text-xs text-muted">Rules followed</p>
              <p class="mt-1 text-sm font-semibold">Yes</p>
            </div>
          </div>
          <div>
            <h3 class="text-xs font-semibold uppercase tracking-wide text-muted">
              Review after exit
            </h3>
            <p class="mt-1.5 text-sm leading-relaxed">
              The entry matched the plan. I felt impatient while waiting, but did not enter early.
              Next time, keep the same entry condition.
            </p>
          </div>
        </div>
      </article>
    </section>

    <section
      class="mx-auto mt-14 w-full max-w-6xl px-4 md:mt-20 md:px-6"
      aria-labelledby="review-title"
    >
      <div
        class="grid gap-6 rounded-3xl border border-border bg-surface p-5 md:grid-cols-[0.8fr_1.2fr] md:gap-10 md:p-8"
      >
        <div>
          <p class="text-xs font-semibold uppercase tracking-wide text-primary">
            Look back with care
          </p>
          <h2 id="review-title" class="mt-1 text-2xl font-bold tracking-tight md:text-3xl">
            A result alone does not explain a decision.
          </h2>
          <p class="mt-3 text-sm leading-relaxed text-muted md:text-base">
            A planned trade can lose, and an impulsive trade can win. Review how you made the
            decision as well as what the market did afterward.
          </p>
        </div>
        <ul class="space-y-3">
          <li
            v-for="prompt in reviewPrompts"
            :key="prompt"
            class="flex items-start gap-3 rounded-xl bg-bg p-3.5 text-sm leading-relaxed"
          >
            <span
              class="mt-0.5 grid h-5 w-5 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-bold text-primary"
              aria-hidden="true"
              >?</span
            >
            <span>{{ prompt }}</span>
          </li>
        </ul>
      </div>
    </section>

    <section
      class="mx-auto mt-14 w-full max-w-4xl px-4 text-center md:mt-20 md:px-6"
      aria-labelledby="journal-cta-title"
    >
      <h2 id="journal-cta-title" class="text-2xl font-bold tracking-tight md:text-3xl">
        Keep your trade history in one place.
      </h2>
      <p class="mx-auto mt-3 max-w-2xl text-sm leading-relaxed text-muted md:text-base">
        Record trades, review your performance, and save a weekly reflection. Your journal stays
        private unless you choose to share a trade.
      </p>
      <NuxtLink
        :to="journalAction.to"
        class="mt-6 inline-flex h-12 items-center justify-center rounded-xl bg-primary px-6 text-sm font-semibold text-on-primary transition hover:opacity-90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
      >
        {{ journalAction.label }}
      </NuxtLink>
      <p class="mt-3 text-xs text-muted">
        Ctemz Journal is a record-keeping tool, not financial advice.
      </p>
    </section>
  </main>
</template>
