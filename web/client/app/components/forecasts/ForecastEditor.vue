<script setup lang="ts">
import imageCompression from 'browser-image-compression'
import { toast } from 'vue-sonner'
import type { Forecast, ForecastDirection, ForecastImage } from '~/types/forecast'
import type { UploadSignature } from '~/types'

const props = defineProps<{ initial: Forecast | null }>()
const emit = defineEmits<{ saved: []; cancel: [] }>()
const api = useApi()
const recordId = ref(props.initial?.id ?? '')
const saving = ref(false)
const loadingImages = ref(!!props.initial)
const existing = ref<ForecastImage[]>([])
const pending = ref<{ file: File; preview: string }[]>([])
const removed = ref<ForecastImage[]>([])
const timeframes = ['M15', 'H1', 'H4', 'D1', 'W1']

function localDate(value?: string): string {
  const date = value ? new Date(value) : new Date(Date.now() + 86_400_000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const form = reactive({
  title: props.initial?.title || (props.initial ? `${props.initial.pair} forecast` : ''),
  pair: props.initial?.pair ?? '',
  direction: (props.initial?.direction ?? 'uncertain') as ForecastDirection,
  timeframe: props.initial?.timeframe ?? 'H1',
  reasoning: props.initial?.reasoning ?? '',
  confirmation: props.initial?.confirmation ?? '',
  invalidation: props.initial?.invalidation ?? '',
  expires: localDate(props.initial?.expires_at),
  public: props.initial?.is_public ?? false,
})

onMounted(async () => {
  if (!recordId.value) return
  try {
    existing.value = await api.get<ForecastImage[]>(`/forecast-journal/${recordId.value}/images`)
  } catch {
    toast.error('Could not load existing images')
  } finally {
    loadingImages.value = false
  }
})
onBeforeUnmount(() => pending.value.forEach(image => URL.revokeObjectURL(image.preview)))

async function addFiles(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const files = [...(input.files ?? [])]
  input.value = ''
  const room = 5 - existing.value.length - pending.value.length
  if (files.length > room) toast.warning('A forecast can contain up to five images')
  for (const file of files.slice(0, Math.max(0, room))) {
    try {
      const compressed = await imageCompression(file, { maxSizeMB: 2, maxWidthOrHeight: 1600, fileType: 'image/webp' })
      const webp = new File([compressed], file.name.replace(/\.\w+$/, '') + '.webp', { type: 'image/webp' })
      pending.value.push({ file: webp, preview: URL.createObjectURL(webp) })
    } catch {
      toast.error(`Could not prepare ${file.name}`)
    }
  }
}

function removePending(index: number): void {
  const [image] = pending.value.splice(index, 1)
  if (image) URL.revokeObjectURL(image.preview)
}
function removeExisting(index: number): void {
  const [image] = existing.value.splice(index, 1)
  if (image) removed.value.push(image)
}

async function upload(file: File): Promise<void> {
  const sig = await api.post<UploadSignature>(`/forecast-journal/${recordId.value}/images/upload-signature`)
  const body = new FormData()
  body.append('file', file)
  body.append('api_key', sig.api_key)
  body.append('timestamp', sig.timestamp)
  body.append('signature', sig.signature)
  body.append('folder', sig.folder)
  body.append('type', sig.type)
  const result = await $fetch<{ public_id: string }>(sig.upload_url, { method: 'POST', body })
  await api.post(`/forecast-journal/${recordId.value}/images`, { public_id: result.public_id })
}

async function save(): Promise<void> {
  if (saving.value || loadingImages.value) return
  const expiry = new Date(form.expires)
  if (Number.isNaN(expiry.getTime()) || (!recordId.value && expiry.getTime() <= Date.now())) {
    toast.error('Choose a valid future review time')
    return
  }
  saving.value = true
  try {
    if (recordId.value && !form.public)
      await api.patch(`/forecast-journal/${recordId.value}/visibility`, { is_public: false })
    const payload = {
      title: form.title, pair: form.pair, direction: form.direction, timeframe: form.timeframe,
      reasoning: form.reasoning, confirmation: form.confirmation, invalidation: form.invalidation,
      expires_at: expiry.toISOString(),
    }
    const saved = recordId.value
      ? await api.put<Forecast>(`/forecast-journal/${recordId.value}`, payload)
      : await api.post<Forecast>('/forecast-journal/', payload)
    recordId.value = saved.id
    while (removed.value.length) {
      const image = removed.value[0]!
      await api.del(`/forecast-journal/${saved.id}/images?public_id=${encodeURIComponent(image.public_id)}`)
      removed.value.shift()
    }
    while (pending.value.length) {
      await upload(pending.value[0]!.file)
      removePending(0)
    }
    if (form.public) {
      if (saved.moderation_status !== 'visible') {
        toast.warning('An admin has restricted this forecast. It cannot appear publicly yet.')
      } else {
        await api.patch(`/forecast-journal/${saved.id}/visibility`, { is_public: true })
      }
    }
    toast.success('Forecast saved')
    emit('saved')
  } catch {
    toast.error('Could not finish saving. Your draft is retained here so you can retry.')
  } finally {
    saving.value = false
  }
}

const field = 'w-full rounded-xl border border-border bg-bg px-3.5 py-2.5 text-sm outline-none focus:border-primary'
</script>

<template>
  <form class="space-y-4 rounded-2xl border border-border bg-surface p-4 md:p-5" @submit.prevent="save">
    <h2 class="font-semibold">{{ initial ? 'Edit forecast' : 'New forecast' }}</h2>
    <label class="block space-y-1.5 text-sm font-medium">
      <span>Title</span>
      <input v-model="form.title" :class="field" maxlength="120" required placeholder="Market outlook title">
    </label>
    <div class="grid gap-3 sm:grid-cols-3">
      <label class="space-y-1.5 text-sm font-medium">
        <span>Market pair</span>
        <input v-model="form.pair" :class="field" maxlength="21" required placeholder="EUR/USD">
      </label>
      <label class="space-y-1.5 text-sm font-medium">
        <span>Direction</span>
        <select v-model="form.direction" :class="field">
          <option value="bullish">Bullish</option><option value="bearish">Bearish</option><option value="uncertain">Uncertain</option>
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
      <span>Market analysis</span>
      <textarea v-model="form.reasoning" :class="field" rows="4" maxlength="5000" required />
    </label>
    <div class="grid gap-3 sm:grid-cols-2">
      <label class="space-y-1.5 text-sm font-medium">
        <span>Confirmation</span><textarea v-model="form.confirmation" :class="field" rows="3" maxlength="5000" />
      </label>
      <label class="space-y-1.5 text-sm font-medium">
        <span>Invalidation</span><textarea v-model="form.invalidation" :class="field" rows="3" maxlength="5000" />
      </label>
    </div>
    <label class="block space-y-1.5 text-sm font-medium">
      <span>Review after (local time)</span><input v-model="form.expires" :class="field" type="datetime-local" required>
    </label>
    <section class="space-y-3">
      <h3 class="text-sm font-semibold">Chart images · {{ existing.length + pending.length }}/5</h3>
      <p v-if="loadingImages" class="text-sm text-muted">Loading images…</p>
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
        <div v-for="(image, index) in existing" :key="image.public_id" class="space-y-1">
          <img :src="image.url" alt="Saved chart" class="h-28 w-full rounded-lg object-cover">
          <button type="button" class="text-xs text-muted hover:text-loss" @click="removeExisting(index)">Remove</button>
        </div>
        <div v-for="(image, index) in pending" :key="image.preview" class="space-y-1">
          <img :src="image.preview" alt="New chart preview" class="h-28 w-full rounded-lg object-cover">
          <button type="button" class="text-xs text-muted hover:text-loss" @click="removePending(index)">Remove</button>
        </div>
      </div>
      <label v-if="existing.length + pending.length < 5 && !loadingImages" class="inline-flex cursor-pointer rounded-xl border border-dashed border-border px-4 py-3 text-sm text-muted">
        <input type="file" accept="image/jpeg,image/png,image/webp" multiple class="sr-only" :disabled="saving" @change="addFiles">
        + Add images
      </label>
    </section>
    <label class="flex items-center gap-3 rounded-xl border border-border p-3 text-sm">
      <input v-model="form.public" type="checkbox">
      <span><strong>Public forecast</strong><span class="block text-muted">Show this forecast on the public feed.</span></span>
    </label>
    <div class="flex gap-2">
      <button type="submit" :disabled="saving || loadingImages" class="rounded-xl bg-primary px-4 py-2.5 text-sm font-semibold text-on-primary disabled:opacity-50">{{ saving ? 'Saving…' : 'Save forecast' }}</button>
      <button type="button" :disabled="saving" class="rounded-xl border border-border px-4 py-2.5 text-sm" @click="emit('cancel')">Cancel</button>
    </div>
  </form>
</template>
