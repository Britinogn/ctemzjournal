<script setup lang="ts">
const props = defineProps<{ images: string[]; pair: string }>()
const index = ref(0)
const dialog = ref<HTMLDialogElement | null>(null)
const opener = ref<HTMLButtonElement | null>(null)
const current = computed(() => props.images[index.value])

watch(() => props.images.length, (length) => {
  if (index.value >= length) index.value = 0
})
function move(step: number): void {
  if (props.images.length < 2) return
  index.value = (index.value + step + props.images.length) % props.images.length
}
function open(): void {
  dialog.value?.showModal()
}
function close(): void {
  dialog.value?.close()
}
function onKey(event: KeyboardEvent): void {
  if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
    event.preventDefault()
    move(event.key === 'ArrowLeft' ? -1 : 1)
  }
}
</script>

<template>
  <div v-if="current" class="space-y-2">
    <button
      ref="opener" type="button" class="block w-full overflow-hidden rounded-xl bg-bg focus-visible:outline-2 focus-visible:outline-primary"
      :aria-label="`Open ${pair} chart ${index + 1} full size`" @click="open"
    >
      <img :src="current" :alt="`${pair} chart ${index + 1}`" class="max-h-[32rem] w-full object-contain" loading="lazy">
    </button>
    <div v-if="images.length > 1" class="flex items-center justify-between gap-2 text-sm text-muted">
      <button type="button" class="rounded-lg border border-border px-3 py-1.5" aria-label="Previous image" @click="move(-1)">←</button>
      <span aria-live="polite">{{ index + 1 }} / {{ images.length }}</span>
      <button type="button" class="rounded-lg border border-border px-3 py-1.5" aria-label="Next image" @click="move(1)">→</button>
    </div>
    <dialog
      ref="dialog" class="m-auto max-h-[95vh] w-[min(96vw,80rem)] max-w-none rounded-2xl border border-border bg-surface p-3 text-text backdrop:bg-black/75"
      aria-label="Forecast chart viewer" @keydown="onKey" @close="opener?.focus()" @click.self="close"
    >
      <div class="space-y-3">
        <div class="flex items-center justify-between gap-2">
          <span class="text-sm font-semibold">{{ pair }} · {{ index + 1 }} / {{ images.length }}</span>
          <button type="button" class="rounded-lg border border-border px-3 py-1.5 text-sm" autofocus @click="close">Close</button>
        </div>
        <img :src="current" :alt="`${pair} chart ${index + 1}`" class="max-h-[75vh] w-full object-contain">
        <div v-if="images.length > 1" class="flex justify-between">
          <button type="button" class="rounded-lg border border-border px-3 py-2 text-sm" @click="move(-1)">Previous</button>
          <button type="button" class="rounded-lg border border-border px-3 py-2 text-sm" @click="move(1)">Next</button>
        </div>
      </div>
    </dialog>
  </div>
</template>
