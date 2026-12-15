<script setup lang="ts">
const steps = [
  {
    number: '01',
    title: 'Log the trade',
    description:
      'Keep the setup, risk, screenshots, emotion, and your reason for entering together.',
    kind: 'trade',
  },
  {
    number: '02',
    title: 'Review your record',
    description:
      'See your performance by account, setup, and pair, alongside the trades behind it.',
    kind: 'dashboard',
  },
  {
    number: '03',
    title: 'Reflect each week',
    description:
      'Write what went well, what you want to improve, and one focus for the coming week.',
    kind: 'review',
  },
] as const
</script>

<template>
  <section
    class="mx-auto w-full max-w-6xl px-4 pt-16 md:px-6 md:pt-20"
    aria-labelledby="tour-title"
  >
    <header class="mx-auto max-w-2xl text-center">
      <p class="text-xs font-semibold uppercase tracking-wide text-primary">A closer look</p>
      <h2 id="tour-title" class="mt-1 text-balance text-2xl font-bold tracking-tight md:text-3xl">
        From a trade entry to a better review.
      </h2>
      <p class="mt-3 text-pretty text-sm leading-relaxed text-muted md:text-base">
        Ctemz Journal brings your trade notes, performance, and weekly reflections into one private
        workspace.
      </p>
      <p class="mt-2 text-xs text-muted">Illustrative previews with sample content.</p>
    </header>

    <ol class="mt-8 grid gap-4 md:grid-cols-3 md:gap-5">
      <li
        v-for="step in steps"
        :key="step.kind"
        class="overflow-hidden rounded-2xl border border-border bg-surface"
      >
        <div class="min-h-56 border-b border-border bg-bg p-4 sm:p-5" aria-hidden="true">
          <template v-if="step.kind === 'trade'">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-muted">New trade</span>
              <span
                class="rounded-full border border-border bg-surface px-2 py-1 text-[10px] font-medium text-muted"
                >Private</span
              >
            </div>
            <div class="mt-4 grid grid-cols-2 gap-2">
              <div class="rounded-lg border border-border bg-surface p-3">
                <p class="text-[10px] text-muted">Pair</p>
                <p class="mt-1 text-sm font-bold">EUR/USD</p>
              </div>
              <div class="rounded-lg border border-border bg-surface p-3">
                <p class="text-[10px] text-muted">Direction</p>
                <p class="mt-1 text-sm font-bold">Long</p>
              </div>
              <div class="rounded-lg border border-border bg-surface p-3">
                <p class="text-[10px] text-muted">Setup</p>
                <p class="mt-1 truncate text-sm font-semibold">Your setup</p>
              </div>
              <div class="rounded-lg border border-border bg-surface p-3">
                <p class="text-[10px] text-muted">Reflection</p>
                <p class="mt-1 text-sm font-semibold">Rules · Emotion</p>
              </div>
            </div>
            <div
              class="mt-2 rounded-lg border border-dashed border-border bg-surface px-3 py-2.5 text-xs text-muted"
            >
              Add notes and chart screenshots
            </div>
          </template>

          <template v-else-if="step.kind === 'dashboard'">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-muted">Performance overview</span>
              <span
                class="rounded-lg border border-border bg-surface px-2 py-1 text-[10px] text-muted"
                >By account</span
              >
            </div>
            <div class="mt-3 grid grid-cols-3 gap-2">
              <div
                v-for="label in ['Win rate', 'Average R', 'Rule rate']"
                :key="label"
                class="rounded-lg border border-border bg-surface p-2.5"
              >
                <p class="text-[9px] text-muted">{{ label }}</p>
                <div class="mt-2 h-2 w-12 rounded-full bg-primary/25" />
              </div>
            </div>
            <div class="mt-2 rounded-lg border border-border bg-surface p-3">
              <div class="flex items-center justify-between text-[10px] text-muted">
                <span>Equity curve</span><span>Calendar</span>
              </div>
              <svg viewBox="0 0 240 54" class="mt-2 h-16 w-full" preserveAspectRatio="none">
                <path
                  d="M0 43 L30 35 L58 39 L88 23 L120 30 L150 17 L180 24 L210 10 L240 15"
                  fill="none"
                  stroke="var(--primary)"
                  stroke-width="2"
                  vector-effect="non-scaling-stroke"
                />
              </svg>
            </div>
            <div class="mt-2 flex gap-2">
              <span
                class="flex-1 rounded-lg border border-border bg-surface px-3 py-2 text-[10px] text-muted"
                >By setup</span
              >
              <span
                class="flex-1 rounded-lg border border-border bg-surface px-3 py-2 text-[10px] text-muted"
                >By pair</span
              >
            </div>
          </template>

          <template v-else>
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-muted">Weekly review</span>
              <span
                class="rounded-full border border-border bg-surface px-2 py-1 text-[10px] text-muted"
                >Choose a week</span
              >
            </div>
            <div class="mt-3 space-y-2">
              <div
                v-for="(label, index) in [
                  'What went well?',
                  'What would you improve?',
                  'Focus for next week',
                ]"
                :key="label"
                class="rounded-lg border border-border bg-surface p-3"
              >
                <p class="text-[10px] font-semibold">{{ label }}</p>
                <div class="mt-2 space-y-1.5">
                  <span class="block h-1.5 w-full rounded-full bg-border" />
                  <span
                    class="block h-1.5 rounded-full bg-border"
                    :class="index === 1 ? 'w-2/3' : 'w-4/5'"
                  />
                </div>
              </div>
            </div>
          </template>
        </div>

        <div class="p-4 sm:p-5">
          <p class="text-xs font-bold tracking-wide text-primary">{{ step.number }}</p>
          <h3 class="mt-1 text-base font-bold">{{ step.title }}</h3>
          <p class="mt-2 text-sm leading-relaxed text-muted">{{ step.description }}</p>
        </div>
      </li>
    </ol>
  </section>
</template>
