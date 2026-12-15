<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    siteName?: string

    /** From /public/site-settings. Used as the headline. */
    tagline?: string | null

    dashboardTo?: string | null
    allowSignups?: boolean
  }>(),
  {
    siteName: 'Ctemz Journal',
    tagline: null,
    dashboardTo: null,
    allowSignups: true,
  },
)

const DEFAULT_HEADLINE = 'Know why you win, and why you lose.'

const headline = computed(() => props.tagline?.trim() || DEFAULT_HEADLINE)

// The primary button always says where it goes.
const primary = computed(() => {
  if (props.dashboardTo) {
    return {
      to: props.dashboardTo,
      label: 'Open your journal',
    }
  }

  if (props.allowSignups) {
    return {
      to: '/auth/signup',
      label: 'Start your journal',
    }
  }

  return {
    to: '/auth/login',
    label: 'Log in to your journal',
  }
})
</script>

<template>
  <section class="relative w-full overflow-hidden pb-12 md:pb-24" :aria-label="`${siteName} hero`">
    <!-- Background image. Lives at <project-root>/public/herotrader.jpg -->
    <!-- <NuxtImg
      src="/herotrader.jpg"
      alt=""
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 h-full w-full object-cover object-center"
      sizes="100vw"
    /> -->

    <!-- <img
      src="/herotrader.jpg"
      alt=""
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 h-full w-full object-cover object-center"
    /> -->

    <!-- Overlay. Keeps text readable without hiding the image. -->
    <!-- <div
      class="absolute inset-0 bg-linear-to-b from-bg/70 via-bg/60 to-bg"
      aria-hidden="true"
    /> -->

    <!-- <div
      class="absolute inset-0 bg-linear-to-b from-black/50 via-black/60 to-black/80"
      aria-hidden="true"
    /> -->

    <!-- Content -->
    <div class="relative mx-auto w-full max-w-6xl px-4 pt-12 text-center md:px-6 md:pt-24">
      <!-- Trust / positioning -->
      <p
        class="inline-flex items-center gap-1.5 rounded-full border border-border bg-surface/80 px-3 py-1 text-xs font-semibold text-primary backdrop-blur"
      >
        <UiAppIcon :icon="LockKeyIcon" :size="14" />
        Private by default
      </p>

      <!-- Headline -->
      <h1
        class="mx-auto mt-5 max-w-3xl text-balance text-4xl font-extrabold leading-[1.08] tracking-tight sm:text-5xl md:text-6xl [text-shadow:0_1px_2px_var(--bg)]"
      >
        {{ headline }}
      </h1>

      <!-- Main value proposition -->
      <p class="mx-auto mt-4 max-w-xl text-pretty text-base text-muted md:text-lg">
        Log every forex trade with its setup, risk and screenshots. See your real numbers, and
        whether you followed your own rules.
      </p>

      <!-- Product positioning -->
      <p class="mx-auto mt-3 max-w-xl text-pretty text-sm font-medium text-primary">
        Your pipbook. Every trade, written down.
      </p>

      <!-- Actions -->
      <div
        class="mx-auto mt-8 flex max-w-sm flex-col items-stretch gap-2.5 sm:max-w-none sm:flex-row sm:items-center sm:justify-center"
      >
        <NuxtLink
          :to="primary.to"
          class="inline-flex h-12 items-center justify-center rounded-xl bg-primary px-7 text-sm font-semibold text-on-primary transition-colors hover:opacity-90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
        >
          {{ primary.label }}
        </NuxtLink>

        <NuxtLink
          to="/journals"
          class="inline-flex h-12 items-center justify-center rounded-xl border border-border bg-surface/80 px-7 text-sm font-semibold backdrop-blur transition-colors hover:border-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
        >
          Browse public journals
        </NuxtLink>
      </div>

      <p class="mt-4 text-sm text-muted">Journals stay private until you choose to share one.</p>
    </div>
  </section>
</template>
